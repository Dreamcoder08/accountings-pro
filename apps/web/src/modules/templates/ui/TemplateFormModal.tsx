import { useEffect, useState, type FormEvent } from "react";
import {
  PLAN_TIERS,
  PLAN_TIER_LIST,
  TEMPLATE_CATEGORIES,
  TEMPLATE_CATEGORY_LABELS,
  TEMPLATE_CATEGORY_LIST,
  type CreateTemplateRequest,
  type PlanTier,
  type Template,
  type TemplateCategory,
} from "@/modules/templates/model/template";
import { BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { Input, Textarea } from "@/shared/ui/Input";
import { Modal } from "@/shared/ui/Modal";
import { Select } from "@/shared/ui/Select";

export interface TemplateFormModalProps {
  open: boolean;
  editingTemplate: Template | null;
  submitting: boolean;
  onClose: () => void;
  onSubmit: (payload: CreateTemplateRequest) => Promise<void>;
}

const FORMAT_OPTIONS = [
  { value: "xlsx", label: "Excel Workbook (.xlsx)" },
  { value: "csv", label: "CSV Dataset (.csv)" },
  { value: "pdf", label: "Audit Report (.pdf)" },
  { value: "json", label: "Structured JSON (.json)" },
] as const;

export function TemplateFormModal({
  open,
  editingTemplate,
  submitting,
  onClose,
  onSubmit,
}: Readonly<TemplateFormModalProps>) {
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [category, setCategory] = useState<TemplateCategory>(
    TEMPLATE_CATEGORIES.BALANCE,
  );
  const [tier, setTier] = useState<PlanTier>(PLAN_TIERS.PRO);
  const [format, setFormat] = useState("xlsx");
  const [validationError, setValidationError] = useState<string | null>(null);

  useEffect(() => {
    if (!open) {
      return;
    }
    if (editingTemplate) {
      setTitle(editingTemplate.title);
      setDescription(editingTemplate.description);
      setCategory(editingTemplate.category);
      setTier(editingTemplate.tier);
      setFormat(editingTemplate.format);
    } else {
      setTitle("");
      setDescription("");
      setCategory(TEMPLATE_CATEGORIES.BALANCE);
      setTier(PLAN_TIERS.PRO);
      setFormat("xlsx");
    }
    setValidationError(null);
  }, [open, editingTemplate]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const cleanTitle = title.trim();
    const cleanDescription = description.trim();
    const cleanFormat = format.trim();

    if (cleanTitle.length < 3) {
      setValidationError("Title must be at least 3 characters.");
      return;
    }
    if (cleanDescription.length < 6) {
      setValidationError("Description must be at least 6 characters.");
      return;
    }

    setValidationError(null);
    await onSubmit({
      title: cleanTitle,
      description: cleanDescription,
      category,
      tier,
      format: cleanFormat || "xlsx",
    });
  }

  const categoryOptions = TEMPLATE_CATEGORY_LIST.map((cat) => ({
    value: cat,
    label: TEMPLATE_CATEGORY_LABELS[cat],
  }));

  const tierOptions = PLAN_TIER_LIST.map((item) => ({
    value: item,
    label: item.charAt(0).toUpperCase() + item.slice(1),
  }));

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={editingTemplate ? "Edit Accounting Template" : "New Accounting Template"}
      description={
        editingTemplate
          ? "Update metadata, tier classification, or export format."
          : "Publish a reusable accounting template to the workspace catalog."
      }
    >
      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <Input
          id="template-title"
          label="Template Title"
          placeholder="e.g., Monthly Payroll Accrual Schedule"
          value={title}
          onChange={(event) => setTitle(event.target.value)}
          required
        />

        <Textarea
          id="template-description"
          label="Description"
          rows={3}
          placeholder="Explain the accounting workflow, compliance standard, and expected outputs."
          value={description}
          onChange={(event) => setDescription(event.target.value)}
          required
        />

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
          <Select
            id="template-category"
            label="Category"
            value={category}
            onChange={(event) =>
              setCategory(event.target.value as TemplateCategory)
            }
            options={categoryOptions}
          />
          <Select
            id="template-tier"
            label="Plan Tier"
            value={tier}
            onChange={(event) => setTier(event.target.value as PlanTier)}
            options={tierOptions}
          />
          <Select
            id="template-format"
            label="Format"
            value={format}
            onChange={(event) => setFormat(event.target.value)}
            options={FORMAT_OPTIONS}
          />
        </div>

        {validationError ? (
          <p className="rounded-xl border border-negative-border bg-negative-soft px-3 py-2 text-xs text-negative">
            {validationError}
          </p>
        ) : null}

        <div className="mt-2 flex items-center justify-end gap-2 border-t border-subtle pt-4">
          <Button
            variant={BUTTON_VARIANT.GHOST}
            onClick={onClose}
            disabled={submitting}
          >
            Cancel
          </Button>
          <Button type="submit" disabled={submitting}>
            {submitting
              ? "Saving..."
              : editingTemplate
                ? "Save Changes"
                : "Create Template"}
          </Button>
        </div>
      </form>
    </Modal>
  );
}
