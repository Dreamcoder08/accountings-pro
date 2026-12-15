import {
  PLAN_TIERS,
  TEMPLATE_CATEGORY_LABELS,
  type PlanTier,
  type Template,
} from "@/modules/templates/model/template";
import { formatRelativeTime } from "@/shared/lib/format";
import { BADGE_TONE, Badge, type BadgeTone } from "@/shared/ui/Badge";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { EditIcon, SparklesIcon, TrashIcon } from "@/shared/ui/Icons";

export interface TemplateCardProps {
  template: Template;
  onEdit?: (template: Template) => void;
  onDelete?: (template: Template) => void;
  onAskCopilot?: (prompt: string) => void;
  compact?: boolean;
}

const TIER_TONES: Record<PlanTier, BadgeTone> = {
  [PLAN_TIERS.BASIC]: BADGE_TONE.NEUTRAL,
  [PLAN_TIERS.PRO]: BADGE_TONE.WARNING,
  [PLAN_TIERS.PREMIUM]: BADGE_TONE.AI,
};

export function TemplateCard({
  template,
  onEdit,
  onDelete,
  onAskCopilot,
  compact = false,
}: Readonly<TemplateCardProps>) {
  return (
    <article className="group flex flex-col justify-between rounded-2xl border border-subtle bg-card p-5 shadow-card transition-all duration-150 hover:border-strong hover:bg-elevated/60">
      <div>
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex flex-wrap items-center gap-1.5">
            <Badge tone={BADGE_TONE.INFO}>
              {TEMPLATE_CATEGORY_LABELS[template.category]}
            </Badge>
            <Badge tone={TIER_TONES[template.tier]}>
              {template.tier.toUpperCase()}
            </Badge>
          </div>
          <span className="rounded-md border border-subtle bg-background px-2 py-0.5 font-mono text-[11px] uppercase text-muted-foreground">
            {template.format}
          </span>
        </div>

        <h3 className="mt-3.5 text-sm font-semibold tracking-tight text-foreground">
          {template.title}
        </h3>
        <p className="mt-1.5 text-xs leading-relaxed text-muted-foreground">
          {template.description}
        </p>
      </div>

      <div className="mt-5 flex items-center justify-between gap-2 border-t border-subtle pt-3.5">
        <span className="text-[11px] text-faint">
          Added {formatRelativeTime(template.createdAt)}
        </span>

        <div className="flex items-center gap-1">
          {onAskCopilot ? (
            <Button
              variant={BUTTON_VARIANT.GHOST}
              size={BUTTON_SIZE.SM}
              onClick={() =>
                onAskCopilot(
                  `Draft a journal entry using the "${template.title}" template (${template.category}).`,
                )
              }
              title="Ask AI Copilot about this template"
            >
              <SparklesIcon size={13} />
              <span>Copilot</span>
            </Button>
          ) : null}

          {!compact && onEdit ? (
            <Button
              variant={BUTTON_VARIANT.GHOST}
              size={BUTTON_SIZE.SM}
              onClick={() => onEdit(template)}
              aria-label={`Edit ${template.title}`}
            >
              <EditIcon size={13} />
            </Button>
          ) : null}

          {!compact && onDelete ? (
            <Button
              variant={BUTTON_VARIANT.GHOST}
              size={BUTTON_SIZE.SM}
              onClick={() => onDelete(template)}
              aria-label={`Delete ${template.title}`}
              className="hover:text-negative"
            >
              <TrashIcon size={13} />
            </Button>
          ) : null}
        </div>
      </div>
    </article>
  );
}
