// Package storage keeps files in any storage that has the S3 interface.
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"time"
	"uuid"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/swift-lab/swift-lab/services/core/internal/ports"
)

const (
	// S3 accepts part numbers up to this one.
	mostParts = 10_000
	// How long storage may take to start answering. Reading a file can take longer.
	answerTime = 30 * time.Second
)

// SettingNames are the environment variables that FromSettings needs.
var SettingNames = []string{
	"S3_ENDPOINT", "S3_PUBLIC_ENDPOINT", "S3_REGION", "S3_ACCESS_KEY_ID", "S3_SECRET_ACCESS_KEY", "S3_BUCKET_SOP_UPLOADS",
}

// Store is the file storage of the core.
type Store struct {
	client  *s3.Client
	links   *s3.PresignClient
	buckets map[ports.FileArea]string
}

// FromSettings does not contact storage, because the core works without it.
func FromSettings(settings map[string]string) (*Store, error) {
	for _, name := range []string{"S3_ENDPOINT", "S3_PUBLIC_ENDPOINT"} {
		address, err := url.Parse(settings[name])
		if err != nil || (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" ||
			address.User != nil || (address.Path != "" && address.Path != "/") {
			return nil, fmt.Errorf("%s is not the address of a storage service", name)
		}
	}
	keys := aws.Credentials{AccessKeyID: settings["S3_ACCESS_KEY_ID"], SecretAccessKey: settings["S3_SECRET_ACCESS_KEY"]}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = answerTime
	client := func(endpoint string) *s3.Client {
		return s3.New(s3.Options{
			BaseEndpoint: aws.String(endpoint),
			Region:       settings["S3_REGION"],
			Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
				return keys, nil
			}),
			HTTPClient:   &http.Client{Transport: transport},
			UsePathStyle: true,
			// Not every storage service knows Amazon's extra checksums, and a browser cannot add
			// them to a link. The core checks the hash of the whole file.
			RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
			ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
		})
	}
	return &Store{
		client: client(settings["S3_ENDPOINT"]),
		// The address is part of the signature, so links are signed for the one the browser uses.
		links:   s3.NewPresignClient(client(settings["S3_PUBLIC_ENDPOINT"])),
		buckets: map[ports.FileArea]string{ports.SOPUploads: settings["S3_BUCKET_SOP_UPLOADS"]},
	}, nil
}

// Bucket names the bucket of an area, for messages to a service that may read it.
func (s *Store) Bucket(area ports.FileArea) (string, error) {
	name, known := s.buckets[area]
	if !known {
		return "", fmt.Errorf("unknown file area %q", area)
	}
	return name, nil
}

// Every file sits under its tenant. An ID in any other form could point somewhere else.
func (s *Store) locate(place ports.FilePlace) (bucket, key *string, err error) {
	name, err := s.Bucket(place.Area)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range []string{place.TenantID, place.FileID} {
		if parsed, err := uuid.Parse(id); err != nil || parsed.String() != id {
			return nil, nil, errors.New("a file place needs a tenant ID and a file ID")
		}
	}
	return aws.String(name), aws.String(place.Key()), nil
}

// StartUpload returns the ID of an upload that arrives in parts.
func (s *Store) StartUpload(ctx context.Context, place ports.FilePlace, contentType string) (string, error) {
	bucket, key, err := s.locate(place)
	if err != nil {
		return "", err
	}
	started, err := s.client.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{
		Bucket: bucket, Key: key, ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", explain("start an upload", err)
	}
	return aws.ToString(started.UploadId), nil
}

// PartLink lets a browser send one part of exactly this size, without any other right.
func (s *Store) PartLink(ctx context.Context, place ports.FilePlace, uploadID string, number int, size int64, lifetime time.Duration) (string, error) {
	bucket, key, err := s.locate(place)
	if err != nil {
		return "", err
	}
	if uploadID == "" || number < 1 || number > mostParts || size < 1 || lifetime <= 0 {
		return "", errors.New("a link needs an upload, a part number, a size and a lifetime")
	}
	link, err := s.links.PresignUploadPart(ctx, &s3.UploadPartInput{
		Bucket: bucket, Key: key, UploadId: aws.String(uploadID),
		PartNumber: aws.Int32(int32(number)), ContentLength: aws.Int64(size),
	}, s3.WithPresignExpires(lifetime))
	if err != nil {
		return "", explain("sign a link", err)
	}
	return link.URL, nil
}

// UploadedParts lists the parts that have arrived, in order.
func (s *Store) UploadedParts(ctx context.Context, place ports.FilePlace, uploadID string) ([]ports.FilePart, error) {
	bucket, key, err := s.locate(place)
	if err != nil {
		return nil, err
	}
	var parts []ports.FilePart
	pages := s3.NewListPartsPaginator(s.client, &s3.ListPartsInput{Bucket: bucket, Key: key, UploadId: aws.String(uploadID)})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, explain("list the parts of an upload", err)
		}
		for _, part := range page.Parts {
			parts = append(parts, ports.FilePart{
				Number: int(aws.ToInt32(part.PartNumber)), Size: aws.ToInt64(part.Size), Tag: aws.ToString(part.ETag),
			})
		}
	}
	slices.SortFunc(parts, func(a, b ports.FilePart) int { return a.Number - b.Number })
	return parts, nil
}

// FinishUpload joins the parts. After it, the links no longer work.
func (s *Store) FinishUpload(ctx context.Context, place ports.FilePlace, uploadID string, parts []ports.FilePart) error {
	bucket, key, err := s.locate(place)
	if err != nil {
		return err
	}
	completed := make([]types.CompletedPart, len(parts))
	for i, part := range parts {
		completed[i] = types.CompletedPart{PartNumber: aws.Int32(int32(part.Number)), ETag: aws.String(part.Tag)}
	}
	_, err = s.client.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{
		Bucket: bucket, Key: key, UploadId: aws.String(uploadID),
		MultipartUpload: &types.CompletedMultipartUpload{Parts: completed},
	})
	return explain("finish an upload", err)
}

// CancelUpload deletes the parts of an unfinished upload. It is safe to repeat.
func (s *Store) CancelUpload(ctx context.Context, place ports.FilePlace, uploadID string) error {
	bucket, key, err := s.locate(place)
	if err != nil {
		return err
	}
	_, err = s.client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{Bucket: bucket, Key: key, UploadId: aws.String(uploadID)})
	if err = explain("cancel an upload", err); errors.Is(err, ports.ErrNoFile) {
		return nil
	}
	return err
}

// Save stores a small file at once.
func (s *Store) Save(ctx context.Context, place ports.FilePlace, contentType string, content []byte) error {
	bucket, key, err := s.locate(place)
	if err != nil {
		return err
	}
	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: bucket, Key: key, ContentType: aws.String(contentType),
		Body: bytes.NewReader(content), ContentLength: aws.Int64(int64(len(content))),
	})
	return explain("save a file", err)
}

// Open reads a file. The caller closes it.
func (s *Store) Open(ctx context.Context, place ports.FilePlace) (io.ReadCloser, error) {
	bucket, key, err := s.locate(place)
	if err != nil {
		return nil, err
	}
	file, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: bucket, Key: key})
	if err != nil {
		return nil, explain("open a file", err)
	}
	return file.Body, nil
}

// Delete is safe to repeat.
func (s *Store) Delete(ctx context.Context, place ports.FilePlace) error {
	bucket, key, err := s.locate(place)
	if err != nil {
		return err
	}
	_, err = s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: bucket, Key: key})
	if err = explain("delete a file", err); errors.Is(err, ports.ErrNoFile) {
		return nil
	}
	return err
}

func explain(action string, err error) error {
	if err == nil {
		return nil
	}
	if answer, ok := errors.AsType[smithy.APIError](err); ok {
		switch answer.ErrorCode() {
		case "NoSuchKey", "NoSuchUpload":
			return fmt.Errorf("%s: %w", action, ports.ErrNoFile)
		}
	}
	return fmt.Errorf("%s: %w", action, err)
}
