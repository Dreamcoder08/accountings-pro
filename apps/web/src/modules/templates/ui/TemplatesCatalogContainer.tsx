import { useEffect, useState } from "react";
import {
  createTemplate,
  deleteTemplate,
  updateTemplate,
} from "@/modules/templates/api/templates-api";
import {
  TEMPLATE_CATEGORY_LABELS,
  TEMPLATE_CATEGORY_LIST,
  type CreateTemplateRequest,
  type Template,
  type TemplateCategory,
} from "@/modules/templates/model/template";
import { TemplateCard } from "@/modules/templates/ui/TemplateCard";
import { TemplateFormModal } from "@/modules/templates/ui/TemplateFormModal";
import { cn } from "@/shared/lib/cn";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { EmptyState } from "@/shared/ui/EmptyState";
import { LayoutGridIcon, PlusIcon, SearchIcon } from "@/shared/ui/Icons";
import { Modal } from "@/shared/ui/Modal";
import { Skeleton } from "@/shared/ui/Skeleton";
import { TOAST_TONE, type ToastTone } from "@/shared/ui/Toast";

const FILTER_ALL = "all" as const;
type CategoryFilter = typeof FILTER_ALL | TemplateCategory;

export interface TemplatesCatalogContainerProps {
  templates: readonly Template[];
  loading: boolean;
  openCreateNonce?: number;
  onRefreshTemplates: () => Promise<void>;
  onAskCopilot: (prompt: string) => void;
  onNotify: (title: string, description: string, tone: ToastTone) => void;
}

export function TemplatesCatalogContainer({
  templates,
  loading,
  openCreateNonce = 0,
  onRefreshTemplates,
  onAskCopilot,
  onNotify,
}: Readonly<TemplatesCatalogContainerProps>) {
  const [selectedCategory, setSelectedCategory] =
    useState<CategoryFilter>(FILTER_ALL);
  const [searchQuery, setSearchQuery] = useState("");
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editingTemplate, setEditingTemplate] = useState<Template | null>(null);
  const [deletingTemplate, setDeletingTemplate] = useState<Template | null>(
    null,
  );
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (openCreateNonce > 0) {
      setEditingTemplate(null);
      setIsFormOpen(true);
    }
  }, [openCreateNonce]);

  const normalizedQuery = searchQuery.trim().toLowerCase();
  const visibleTemplates = templates.filter((item) => {
    const matchesCategory =
      selectedCategory === FILTER_ALL || item.category === selectedCategory;
    if (!matchesCategory) {
      return false;
    }
    if (normalizedQuery.length === 0) {
      return true;
    }
    return (
      item.title.toLowerCase().includes(normalizedQuery) ||
      item.description.toLowerCase().includes(normalizedQuery) ||
      item.format.toLowerCase().includes(normalizedQuery) ||
      item.tier.toLowerCase().includes(normalizedQuery)
    );
  });

  function handleOpenCreate() {
    setEditingTemplate(null);
    setIsFormOpen(true);
  }

  function handleOpenEdit(template: Template) {
    setEditingTemplate(template);
    setIsFormOpen(true);
  }

  async function handleFormSubmit(payload: CreateTemplateRequest) {
    setSubmitting(true);
    try {
      if (editingTemplate) {
        await updateTemplate(editingTemplate.id, payload);
        onNotify(
          "Template updated",
          `"${payload.title}" has been saved.`,
          TOAST_TONE.SUCCESS,
        );
      } else {
        await createTemplate(payload);
        onNotify(
          "Template created",
          `"${payload.title}" is now available in the library.`,
          TOAST_TONE.SUCCESS,
        );
      }
      setIsFormOpen(false);
      setEditingTemplate(null);
      await onRefreshTemplates();
    } catch (err) {
      onNotify(
        "Unable to save template",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setSubmitting(false);
    }
  }

  async function handleConfirmDelete() {
    if (!deletingTemplate) {
      return;
    }
    setSubmitting(true);
    try {
      await deleteTemplate(deletingTemplate.id);
      onNotify(
        "Template deleted",
        `"${deletingTemplate.title}" was removed.`,
        TOAST_TONE.INFO,
      );
      setDeletingTemplate(null);
      await onRefreshTemplates();
    } catch (err) {
      onNotify(
        "Unable to delete template",
        err instanceof Error ? err.message : "Unexpected API error.",
        TOAST_TONE.ERROR,
      );
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <section className="mx-auto flex w-full max-w-6xl flex-col gap-6">
      <header className="flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
        <div>
          <p className="text-xs font-medium uppercase tracking-wider text-faint">
            Standardized Workflows
          </p>
          <h1 className="mt-1.5 font-display text-3xl leading-[1.1] font-normal tracking-tight text-foreground sm:text-[2.2rem]">
            Templates Library
          </h1>
          <p className="mt-1.5 text-sm text-muted-foreground">
            Create, curate, and launch compliance-ready accounting templates across
            every financial domain.
          </p>
        </div>

        <Button onClick={handleOpenCreate}>
          <PlusIcon size={15} />
          <span>New Template</span>
        </Button>
      </header>

      <div className="flex flex-col gap-3 rounded-2xl border border-subtle bg-card p-3 shadow-card sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap items-center gap-1.5">
          <button
            type="button"
            onClick={() => setSelectedCategory(FILTER_ALL)}
            className={cn(
              "cursor-pointer rounded-xl px-3 py-1.5 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
              selectedCategory === FILTER_ALL
                ? "bg-primary text-primary-foreground shadow-2xs"
                : "text-muted-foreground hover:bg-subtle-fill hover:text-foreground",
            )}
          >
            All ({templates.length})
          </button>
          {TEMPLATE_CATEGORY_LIST.map((category) => {
            const count = templates.filter(
              (item) => item.category === category,
            ).length;
            return (
              <button
                key={category}
                type="button"
                onClick={() => setSelectedCategory(category)}
                className={cn(
                  "cursor-pointer rounded-xl px-3 py-1.5 text-xs font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
                  selectedCategory === category
                    ? "bg-primary text-primary-foreground shadow-2xs"
                    : "text-muted-foreground hover:bg-subtle-fill hover:text-foreground",
                )}
              >
                {TEMPLATE_CATEGORY_LABELS[category]} ({count})
              </button>
            );
          })}
        </div>

        <div className="relative w-full sm:w-64">
          <SearchIcon
            size={14}
            className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-faint"
          />
          <input
            type="search"
            value={searchQuery}
            onChange={(event) => setSearchQuery(event.target.value)}
            placeholder="Filter templates..."
            aria-label="Filter templates"
            className="h-8 w-full rounded-xl border border-input bg-background pr-3 pl-8 text-xs text-foreground placeholder:text-faint transition-colors focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50"
          />
        </div>
      </div>

      {loading ? (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          <Skeleton className="h-48" />
          <Skeleton className="h-48" />
          <Skeleton className="h-48" />
        </div>
      ) : visibleTemplates.length === 0 ? (
        <EmptyState
          icon={<LayoutGridIcon size={20} />}
          title="No matching templates"
          description="Adjust your category filter or search query, or publish a new accounting template."
          action={
            <Button size={BUTTON_SIZE.SM} onClick={handleOpenCreate}>
              <PlusIcon size={14} />
              <span>Create Template</span>
            </Button>
          }
        />
      ) : (
        <div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          {visibleTemplates.map((template) => (
            <TemplateCard
              key={template.id}
              template={template}
              onEdit={handleOpenEdit}
              onDelete={(item) => setDeletingTemplate(item)}
              onAskCopilot={onAskCopilot}
            />
          ))}
        </div>
      )}

      <TemplateFormModal
        open={isFormOpen}
        editingTemplate={editingTemplate}
        submitting={submitting}
        onClose={() => {
          setIsFormOpen(false);
          setEditingTemplate(null);
        }}
        onSubmit={handleFormSubmit}
      />

      <Modal
        open={deletingTemplate !== null}
        onClose={() => setDeletingTemplate(null)}
        title="Delete Template"
        description="This action permanently removes the template from the workspace."
        maxWidthClass="max-w-md"
      >
        <p className="text-sm text-muted-foreground">
          Are you sure you want to delete{" "}
          <span className="font-medium text-foreground">
            {deletingTemplate?.title}
          </span>
          ?
        </p>
        <div className="mt-5 flex items-center justify-end gap-2">
          <Button
            variant={BUTTON_VARIANT.GHOST}
            onClick={() => setDeletingTemplate(null)}
            disabled={submitting}
          >
            Cancel
          </Button>
          <Button
            variant={BUTTON_VARIANT.DANGER}
            onClick={handleConfirmDelete}
            disabled={submitting}
          >
            {submitting ? "Deleting..." : "Delete Template"}
          </Button>
        </div>
      </Modal>
    </section>
  );
}
