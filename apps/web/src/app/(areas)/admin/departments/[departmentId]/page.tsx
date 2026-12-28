import type { Metadata } from "next";
import { DepartmentPage } from "@/features/people/department-page";
import { work } from "../../../../../../messages/en-work";

export const metadata: Metadata = { title: work.departments.details };

export default async function Page({
  params,
}: Readonly<{ params: Promise<{ departmentId: string }> }>) {
  const { departmentId } = await params;
  // A key for each one, so that a form never keeps the values of another.
  return <DepartmentPage key={departmentId} departmentId={departmentId} />;
}
