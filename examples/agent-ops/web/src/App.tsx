import { useState } from "react";
import { Button, PageShell, ResourcePage } from "@octarq/plugin-sdk";

export function App() {
  const [active, setActive] = useState("agents");
  return (
    <PageShell title="Agent Ops" description="Manage tenant-scoped records with audited CRUD and MCP tools.">
      <div className="mb-4 flex flex-wrap gap-2">
          <Button key="agents" variant={active === "agents" ? "primary" : "secondary"} onClick={() => setActive("agents")}>Agents</Button>
          <Button key="runs" variant={active === "runs" ? "primary" : "secondary"} onClick={() => setActive("runs")}>Runs</Button>
          <Button key="approvals" variant={active === "approvals" ? "primary" : "secondary"} onClick={() => setActive("approvals")}>Approvals</Button>
          <Button key="usage_events" variant={active === "usage_events" ? "primary" : "secondary"} onClick={() => setActive("usage_events")}>Usage events</Button>
      </div>
      {active === "agents" ? <ResourcePage resource="agents" title="Agents" description="Model configuration for each tenant agent." /> : null}
      {active === "runs" ? <ResourcePage resource="runs" title="Runs" description="Agent task runs with token and cost accounting." /> : null}
      {active === "approvals" ? <ResourcePage resource="approvals" title="Approvals" description="Human approval queue for agent actions." /> : null}
      {active === "usage_events" ? <ResourcePage resource="usage_events" title="Usage events" description="Tenant usage ledger entries for billing." /> : null}
    </PageShell>
  );
}
