import assert from "node:assert/strict";
import { test } from "node:test";
import { findPaymentTypes, paymentTypeNames } from "./isolation.mjs";
import { validateTargets } from "./targets.mjs";

const services = {
  core: {},
  payments: {},
  intelligence: {},
  realtime: {},
  web: {},
};
const check = (contracts, text = "{}") =>
  validateTargets({ services, contracts }, Object.keys(contracts), () => text);

test("an internal payment contract may go to core and payments only", () => {
  const file = "json-schema/x.json";
  assert.deepEqual(
    check({ [file]: { payment: "internal", for: ["core", "payments"] } }),
    [],
  );
  for (const service of ["intelligence", "web"]) {
    const problems = check({
      [file]: { payment: "internal", for: ["core", service] },
    });
    assert.match(problems.join(), new RegExp(`cannot.*${service}`));
  }
});

test("Finance's contract may go to core and web only, without internal data", () => {
  const file = "openapi/x.yaml";
  const contract = { payment: "finance", for: ["core", "web"] };
  assert.deepEqual(check({ [file]: contract }, "PaymentProof"), []);
  assert.match(
    check({ [file]: contract }, "providerReference").join(),
    /must not reach .*web/,
  );
  for (const service of ["intelligence", "realtime"]) {
    const problems = check({ [file]: { ...contract, for: ["core", service] } });
    assert.match(problems.join(), new RegExp(`cannot.*${service}`));
  }
});

test("an unknown payment kind is refused", () => {
  const problems = check({ "a.json": { payment: true, for: ["web"] } });
  assert.match(problems.join(), /unknown payment kind/);
});

test("the payment service's own data in an ordinary contract is refused", () => {
  for (const word of [
    "paymentRequestId",
    "payment_link",
    "providerReference",
    "manual-transactions",
    "events.domain.payment",
  ]) {
    const problems = check({ "a.json": { for: ["core", "web"] } }, word);
    assert.match(problems.join(), /Payment isolation/, word);
  }
});

test("business amounts may go to the web app, but not to intelligence or real-time", () => {
  for (const word of [
    "amountDue",
    "amount_paid",
    "quoteTotal",
    "invoiceAmount",
    "BusinessAmounts",
    "paymentStatus",
    "checkoutUrl",
    "PaymentMismatch",
    "manualReference",
  ]) {
    assert.deepEqual(check({ "a.json": { for: ["core", "web"] } }, word), []);
    for (const service of ["intelligence", "realtime"]) {
      const problems = check({ "a.json": { for: ["web", service] } }, word);
      assert.match(problems.join(), new RegExp(`must not reach ${service}`));
    }
  }
});

test("status labels and the isPayment marker are not payment data", () => {
  const text = "payment_confirmation isPayment payment step";
  assert.deepEqual(check({ "a.json": { for: ["web"] } }, text), []);
});

test("a contract without a target, or a target without a contract, is refused", () => {
  const targets = { services, contracts: { "gone.json": { for: ["core"] } } };
  assert.equal(validateTargets(targets, ["new.json"], () => "").length, 2);
});

test("payment types copied into another service are found by name", () => {
  const texts = {
    "pay.yaml":
      "components:\n  schemas:\n    Money:\n      type: object\n    Settlement:\n      type: object\n  responses:\n    Other:\n",
    "message.json": '{"title":"Settlement changed","$defs":{"Payout":{}}}',
    "finance.yaml":
      "components:\n  schemas:\n    Receipt:\n      type: object\n",
    "core.yaml": "components:\n  schemas:\n    Money:\n      type: object\n",
  };
  const namesFor = (service) =>
    paymentTypeNames(
      {
        "pay.yaml": { payment: "internal", for: ["core"] },
        "message.json": { payment: "internal", for: ["core"] },
        "core.yaml": { for: ["core", "web"] },
        "finance.yaml": { payment: "finance", for: ["core", "web"] },
      },
      (file) => texts[file],
      service,
    );
  const names = namesFor("web");
  assert.deepEqual(names, ["Payout", "Settlement", "Settlementchanged"]);
  assert.ok(namesFor("intelligence").includes("Receipt"));
  const files = [
    {
      path: "apps/web/a.ts",
      service: "web",
      text: "const a = 1;\ntype B = Settlement;",
    },
    {
      path: "services/intelligence/b.py",
      service: "intelligence",
      text: "status: PaymentStatus",
    },
    {
      path: "apps/web/c.ts",
      service: "web",
      text: "type C = Money;\nconst due = record.amounts?.amountDue;",
    },
    {
      path: "apps/web/d.ts",
      service: "web",
      text: "const id = paymentRequestId;",
    },
  ];
  assert.deepEqual(findPaymentTypes(files, names), [
    'apps/web/a.ts:2 contains "Settlement"',
    'services/intelligence/b.py:1 contains "PaymentStatus"',
    'apps/web/d.ts:1 contains "paymentRequest"',
  ]);
});
