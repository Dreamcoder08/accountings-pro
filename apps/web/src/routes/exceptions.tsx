import { createFileRoute } from "@tanstack/react-router";
import { ExceptionQueueContainer } from "@/modules/exceptions/ui/ExceptionQueueContainer";
import { useWorkspace } from "@/modules/workspace/model/workspace-context";

export const Route = createFileRoute("/exceptions")({
  component: ExceptionsRoutePage,
});

function ExceptionsRoutePage() {
  const { exceptions, exceptionsLoading, refreshExceptionsData, notify } =
    useWorkspace();

  return (
    <ExceptionQueueContainer
      exceptions={exceptions}
      loading={exceptionsLoading}
      onExceptionsMutated={refreshExceptionsData}
      onNotify={notify}
    />
  );
}
