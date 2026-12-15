import { createFileRoute } from "@tanstack/react-router";
import { WorkspaceShellContainer } from "@/modules/workspace/ui/WorkspaceShellContainer";

export const Route = createFileRoute("/")({
  component: HomePage,
});

function HomePage() {
  return <WorkspaceShellContainer />;
}
