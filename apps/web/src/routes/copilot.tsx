import { createFileRoute } from "@tanstack/react-router";
import { CopilotCanvasContainer } from "@/modules/copilot/ui/CopilotCanvasContainer";
import { WORKSPACE_ROUTES } from "@/modules/workspace/model/workspace";
import { useWorkspace } from "@/modules/workspace/model/workspace-context";

export const Route = createFileRoute("/copilot")({
  component: CopilotRoutePage,
});

function CopilotRoutePage() {
  const {
    summary,
    templates,
    pendingCopilotPrompt,
    consumePendingCopilotPrompt,
    handleOpenDraftInLedger,
    navigateTo,
    refreshLedgerData,
    notify,
  } = useWorkspace();

  return (
    <CopilotCanvasContainer
      summary={summary}
      templateCount={templates.length}
      pendingPrompt={pendingCopilotPrompt}
      onConsumePendingPrompt={consumePendingCopilotPrompt}
      onOpenDraftInLedger={handleOpenDraftInLedger}
      onNavigateToTemplates={() => navigateTo(WORKSPACE_ROUTES.TEMPLATES)}
      onLedgerMutated={refreshLedgerData}
      onNotify={notify}
    />
  );
}
