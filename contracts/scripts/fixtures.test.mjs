// Checks the hand-made Blueprints against the rules in docs/PRD.md section 5.5 and their SOPs.
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const folder = fileURLToPath(
  new URL("../../tests/fixtures/sops/", import.meta.url),
);
const SUFFIX = ".blueprint.json";

export function findProblems(blueprint) {
  const problems = [];
  const need = (ok, message) => ok || problems.push(message);
  const { process, roles, nodes, transitions } = blueprint;
  const ids = (list) => new Set(list.map(({ id }) => id));
  const roleIds = ids(roles);
  const nodeIds = ids(nodes);
  const stateIds = ids(blueprint.states);
  const fields = new Map(
    blueprint.recordTypes.flatMap((type) => type.fields.map((f) => [f.id, f])),
  );
  const hasMoney = (field) =>
    field?.type === "money" || (field?.itemFields ?? []).some(hasMoney);
  const from = (id) => transitions.filter((t) => t.fromNodeId === id);
  const reach = (starts, next) => {
    const seen = new Set(starts);
    for (const id of seen) next(id).forEach((other) => seen.add(other));
    return seen;
  };

  for (const list of ["roles", "states", "agents", "nodes", "transitions"])
    need(
      ids(blueprint[list]).size === blueprint[list].length,
      `repeated ID in ${list}`,
    );
  const typeOf = new Map(nodes.map(({ id, type }) => [id, type]));
  for (const { id, fromNodeId, toNodeId, loop, onTaken } of transitions) {
    need(nodeIds.has(fromNodeId) && nodeIds.has(toNodeId), `${id}: no node`);
    need(!loop || roleIds.has(loop.onLimit.roleId), `${id}: no role`);
    need(!onTaken || roleIds.has(onTaken.roleId), `${id}: no role for a case`);
    need(
      !onTaken || typeOf.get(fromNodeId) === "decision",
      `${id}: only a path from a decision may open a case`,
    );
  }
  for (const { id, onLate } of blueprint.exceptions)
    need(roleIds.has(onLate.roleId), `${id}: no role`);

  const ofType = (type) => nodes.filter((node) => node.type === type);
  const starts = ofType("start").map(({ id }) => id);
  const ends = ofType("end").map(({ id }) => id);
  need(starts.length === 1, "there must be one start");
  const reached = reach(starts, (id) => from(id).map((t) => t.toNodeId));
  const finishing = reach(ends, (id) =>
    transitions.filter((t) => t.toNodeId === id).map((t) => t.fromNodeId),
  );

  const agents = new Map(blueprint.agents.map((agent) => [agent.id, agent]));
  for (const node of nodes) {
    const out = from(node.id);
    need(reached.has(node.id), `${node.id}: cannot be reached`);
    need(finishing.has(node.id), `${node.id}: does not reach an end`);
    need(!node.stateId || stateIds.has(node.stateId), `${node.id}: no state`);
    for (const { fieldId } of node.form ?? [])
      need(fields.has(fieldId), `${node.id}: unknown field ${fieldId}`);
    if (node.type === "task" || node.type === "approval")
      need(roleIds.has(node.roleId), `${node.id}: no role`);
    if (node.type === "agent_task") {
      need(agents.has(node.agentId), `${node.id}: no agent`);
      need(roleIds.has(node.fallbackRoleId), `${node.id}: no fallback role`);
      need(!node.isPayment, `${node.id}: agent on a payment step`);
      for (const id of node.grantedFieldIds) {
        need(fields.has(id), `${node.id}: unknown field ${id}`);
        need(!hasMoney(fields.get(id)), `${node.id}: agent gets money ${id}`);
      }
    }
    if (node.type === "decision")
      need(
        out.filter((t) => t.isDefault).length === 1 &&
          out.every((t) => t.isDefault || t.condition),
        `${node.id}: needs one default path and conditions on the others`,
      );
    if (node.type === "approval")
      need(
        ["approved", "rejected"].every((result) =>
          out.some((t) => t.approvalResult === result),
        ),
        `${node.id}: needs a path for both results`,
      );
    if (node.type === "parallel_split")
      need(
        ofType("parallel_join").some((j) => j.splitNodeId === node.id),
        `${node.id}: no matching join`,
      );
  }

  const conditionFields = JSON.stringify(transitions).matchAll(
    /"(?:field|otherField)":"(record|step)\.([a-z0-9_]+)/g,
  );
  for (const [, kind, id] of conditionFields)
    need(
      (kind === "record" ? fields : nodeIds).has(id),
      `condition uses unknown ${kind} ${id}`,
    );

  // A record field may be compared only with one of the same type and currency.
  const kind = ({ type, currency = "" }) => `${type} ${currency}`;
  const pairs = JSON.stringify(transitions).matchAll(
    /"field":"record\.([a-z0-9_]+)","operator":"[a-z_]+","otherField":"record\.([a-z0-9_]+)"/g,
  );
  for (const [, one, other] of pairs)
    need(
      fields.has(one) &&
        fields.has(other) &&
        kind(fields.get(one)) === kind(fields.get(other)),
      `${one} cannot be compared with ${other}`,
    );

  // Without the limited loops, no step may lead back to itself.
  const forward = (id) =>
    from(id)
      .filter((t) => !t.loop)
      .map((t) => t.toNodeId);
  for (const { id } of nodes)
    need(!reach(forward(id), forward).has(id), `${id}: loop without a limit`);

  if (nodes.some((node) => node.isPayment)) {
    need(
      roleIds.has(process.cancellationEscalationRoleId) &&
        roleIds.has(process.cancellationFinalEscalationRoleId),
      "a process with a payment step needs both escalation roles",
    );
    need(
      nodes.some((node) => node.isIrreversible),
      "no step is marked as impossible to undo",
    );
  }
  const links = [
    ...blueprint.rules.flatMap((rule) => rule.nodeIds),
    ...blueprint.exceptions.map((item) => item.nodeId),
    ...blueprint.metrics.flatMap((m) => [m.fromNodeId, m.toNodeId ?? []]),
  ].flat();
  for (const id of links) need(nodeIds.has(id), `unknown step ${id}`);
  return problems;
}

function origins(value) {
  if (typeof value !== "object" || value === null) return [];
  return Object.entries(value).flatMap(([key, item]) =>
    key === "origin" ? [item] : origins(item),
  );
}

const names = readdirSync(folder)
  .filter((file) => file.endsWith(SUFFIX))
  .map((file) => file.slice(0, -SUFFIX.length));
const read = (file) => readFileSync(`${folder}${file}`, "utf8");

test("every fixture is synthetic and complete", () => {
  assert.ok(names.length > 0);
  assert.deepEqual(
    readdirSync(folder).sort(),
    names.flatMap((name) => [`${name}${SUFFIX}`, `${name}.md`]).sort(),
  );
  for (const name of names) {
    assert.match(name, /^synthetic-/);
    assert.match(read(`${name}.md`), /^# SYNTHETIC/);
    assert.match(JSON.parse(read(name + SUFFIX)).process.name, /^SYNTHETIC/);
  }
});

for (const name of names) {
  const blueprint = JSON.parse(read(name + SUFFIX));

  test(`${name} follows the Blueprint rules`, () => {
    assert.deepEqual(findProblems(blueprint), []);
  });

  // A block is a piece of text between blank lines, counted from 0.
  test(`${name} points to the right SOP passages`, () => {
    const blocks = read(`${name}.md`)
      .trim()
      .split(/\r?\n\s*\n/);
    const sources = origins(blueprint).filter((origin) => !origin.isSuggestion);
    assert.ok(sources.length > 0);
    for (const { source } of sources) {
      assert.equal(source.documentId, blueprint.sources[0].documentId);
      const number = source.label.replace("SOP ", "");
      assert.ok(
        blocks[source.firstBlock]?.startsWith(`${number} `),
        `${source.label} is not in block ${source.firstBlock}`,
      );
    }
  });

  test(`${name}: a broken copy is refused`, () => {
    const broken = (change) => {
      const copy = structuredClone(blueprint);
      change(copy);
      return findProblems(copy).join("\n");
    };
    const agentTask = (copy) => copy.nodes.find((n) => n.type === "agent_task");
    const money = blueprint.recordTypes[0].fields.find(
      (field) => field.type === "money",
    ).id;
    assert.match(
      broken((copy) => agentTask(copy).grantedFieldIds.push(money)),
      /agent gets money/,
    );
    assert.match(
      broken((copy) => copy.transitions.forEach((t) => delete t.loop)),
      /loop without a limit/,
    );
    assert.match(
      broken((copy) => copy.transitions.forEach((t) => delete t.isDefault)),
      /needs one default path/,
    );
    assert.match(
      broken((copy) => {
        copy.transitions[0].onTaken = {
          action: "open_case",
          roleId: "nobody",
        };
      }),
      /no role for a case[\s\S]*only a path from a decision/,
    );
    assert.match(
      broken((copy) => {
        const text = JSON.stringify(copy.transitions);
        copy.transitions = JSON.parse(
          text.replaceAll(
            '"otherField":"record.quote_total"',
            '"otherField":"record.discount_pct"',
          ),
        );
      }),
      /po_total cannot be compared with discount_pct/,
    );
    assert.match(
      broken((copy) => copy.transitions.shift()),
      /cannot be reached/,
    );
  });
}
