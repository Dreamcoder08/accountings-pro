import { cva } from "class-variance-authority";
import type { Ref, SelectHTMLAttributes } from "react";
import { cn } from "@/shared/lib/cn";
import { ChevronDownIcon } from "@/shared/ui/Icons";

export const selectVariants = cva(
  "h-9 w-full appearance-none rounded-xl border border-input bg-background pr-8 pl-3 text-sm text-foreground transition-all duration-150 focus-visible:border-ring focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50",
);

export interface SelectOption {
  value: string;
  label: string;
}

export interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  label?: string;
  options: readonly SelectOption[];
  ref?: Ref<HTMLSelectElement>;
}

export function Select({
  label,
  options,
  className,
  id,
  ref,
  ...props
}: Readonly<SelectProps>) {
  return (
    <div data-slot="field" className="flex flex-col gap-1.5">
      {label ? (
        <label
          htmlFor={id}
          data-slot="label"
          className="text-xs font-medium text-muted-foreground"
        >
          {label}
        </label>
      ) : null}
      <div className="relative">
        <select
          ref={ref}
          id={id}
          data-slot="select"
          className={cn(selectVariants(), className)}
          {...props}
        >
          {options.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
        <ChevronDownIcon
          size={14}
          className="pointer-events-none absolute top-1/2 right-2.5 -translate-y-1/2 text-faint"
        />
      </div>
    </div>
  );
}
