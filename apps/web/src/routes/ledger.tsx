import { createFileRoute } from "@tanstack/react-router";
import { LedgerValidatorContainer } from "@/modules/ledger/ui/LedgerValidatorContainer";
import { useWorkspace } from "@/modules/workspace/model/workspace-context";

export const Route = createFileRoute("/ledger")({
  component: LedgerRoutePage,
});

function LedgerRoutePage() {
  const {
    entries,
    periods,
    accounts,
    ledgerLoading,
    draftForLedger,
    clearDraftForLedger,
    refreshLedgerData,
    notify,
  } = useWorkspace();

  return (
    <LedgerValidatorContainer
      entries={entries}
      periods={periods}
      accounts={accounts}
      loading={ledgerLoading}
      initialDraft={draftForLedger}
      onClearDraft={clearDraftForLedger}
      onLedgerMutated={refreshLedgerData}
      onNotify={notify}
    />
  );
}
