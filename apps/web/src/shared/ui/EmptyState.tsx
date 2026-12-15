import { cva } from "class-variance-authority";
import type { ReactNode } from "react";
import { cn } from "@/shared/lib/cn";

export const emptyStateVariants = cva(
  "flex flex-col items-center justify-center rounded-2xl border border-dashed border-strong bg-card/60 px-6 py-12 text-center shadow-card",
);

export interface EmptyStateProps {
  icon?: ReactNode;
  title: string;
  description: string;
  action?: ReactNode;
  className?: string;
}

export function EmptyState({
  icon,
  title,
  description,
  action,
  className,
}: Readonly<EmptyStateProps>) {
  return (
    <div
      data-slot="empty-state"
      className={cn(emptyStateVariants(), className)}
    >
      {icon ? (
        <div className="mb-3 flex h-11 w-11 items-center justify-center rounded-xl border border-subtle bg-elevated text-muted-foreground">
          {icon}
        </div>
      ) : null}
      <h3 className="text-sm font-semibold tracking-tight text-foreground">
        {title}
      </h3>
      <p className="mt-1 max-w-sm text-xs leading-relaxed text-muted-foreground">
        {description}
      </p>
      {action ? <div className="mt-4">{action}</div> : null}
    </div>
  );
}
