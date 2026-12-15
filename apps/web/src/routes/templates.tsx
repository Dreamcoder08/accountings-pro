import { createFileRoute } from "@tanstack/react-router";
import { TemplatesCatalogContainer } from "@/modules/templates/ui/TemplatesCatalogContainer";
import { useWorkspace } from "@/modules/workspace/model/workspace-context";

export const Route = createFileRoute("/templates")({
  component: TemplatesRoutePage,
});

function TemplatesRoutePage() {
  const {
    templates,
    templatesLoading,
    openCreateTemplateNonce,
    refreshTemplatesData,
    handleAskCopilot,
    notify,
  } = useWorkspace();

  return (
    <TemplatesCatalogContainer
      templates={templates}
      loading={templatesLoading}
      openCreateNonce={openCreateTemplateNonce}
      onRefreshTemplates={refreshTemplatesData}
      onAskCopilot={handleAskCopilot}
      onNotify={notify}
    />
  );
}
