import { createFileRoute } from "@tanstack/react-router";
import { TrialBalanceView } from "@/modules/ledger/ui/TrialBalanceView";
import { useWorkspace } from "@/modules/workspace/model/workspace-context";

export const Route = createFileRoute("/trial-balance")({
  component: TrialBalanceRoutePage,
});

function TrialBalanceRoutePage() {
  const { summary, ledgerLoading, handleAskCopilot } = useWorkspace();

  return (
    <TrialBalanceView
      summary={summary}
      loading={ledgerLoading}
      onAnalyzeWithCopilot={() =>
        handleAskCopilot("Analyze current trial balance")
      }
    />
  );
}
