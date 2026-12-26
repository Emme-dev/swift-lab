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

test("a payment contract may go to core and payments only", () => {
  const file = "json-schema/x.json";
  assert.deepEqual(
    check({ [file]: { payment: true, for: ["core", "payments"] } }),
    [],
  );
  for (const service of ["intelligence", "web"]) {
    const problems = check({
      [file]: { payment: true, for: ["core", service] },
    });
    assert.match(problems.join(), new RegExp(`cannot.*${service}`));
  }
});

test("the payment service's own data in an ordinary contract is refused", () => {
  for (const word of [
    "paymentRequestId",
    "payment_link",
    "providerReference",
    "manualReference",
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
    "core.yaml": "components:\n  schemas:\n    Money:\n      type: object\n",
  };
  const names = paymentTypeNames(
    {
      "pay.yaml": { payment: true },
      "message.json": { payment: true },
      "core.yaml": {},
    },
    (file) => texts[file],
  );
  assert.deepEqual(names, ["Payout", "Settlement", "Settlementchanged"]);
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
