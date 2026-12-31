import { useState } from "react";
import { Button, PageShell, ResourcePage } from "@octarq/plugin-sdk";

export function App() {
  const [active, setActive] = useState("customers");
  return (
    <PageShell title="Helpdesk SaaS" description="Manage tenant-scoped records with audited CRUD and MCP tools.">
      <div className="mb-4 flex flex-wrap gap-2">
          <Button key="customers" variant={active === "customers" ? "primary" : "secondary"} onClick={() => setActive("customers")}>Customers</Button>
          <Button key="tickets" variant={active === "tickets" ? "primary" : "secondary"} onClick={() => setActive("tickets")}>Tickets</Button>
          <Button key="messages" variant={active === "messages" ? "primary" : "secondary"} onClick={() => setActive("messages")}>Messages</Button>
      </div>
      {active === "customers" ? <ResourcePage resource="customers" title="Customers" description="Tenant-scoped customer records with plan and search." /> : null}
      {active === "tickets" ? <ResourcePage resource="tickets" title="Tickets" description="Support tickets with status, priority, assignee, and due date." /> : null}
      {active === "messages" ? <ResourcePage resource="messages" title="Messages" description="Conversation messages linked to a ticket." /> : null}
    </PageShell>
  );
}
