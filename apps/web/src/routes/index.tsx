import { createFileRoute } from "@tanstack/react-router";
import { ExecutiveBriefingView } from "@/modules/briefing/ui/ExecutiveBriefingView";
import { useWorkspace } from "@/modules/workspace/model/workspace-context";

export const Route = createFileRoute("/")({
  component: BriefingRoutePage,
});

function BriefingRoutePage() {
  const {
    briefing,
    briefingLoading,
    refreshBriefingData,
    navigateTo,
    handleAskCopilot,
  } = useWorkspace();

  return (
    <ExecutiveBriefingView
      briefing={briefing}
      loading={briefingLoading}
      onRefresh={refreshBriefingData}
      onNavigate={navigateTo}
      onAskCopilot={handleAskCopilot}
    />
  );
}
