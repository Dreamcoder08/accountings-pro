import type { Ref, SelectHTMLAttributes } from "react";
import { cn } from "@/shared/lib/cn";
import { ChevronDownIcon } from "@/shared/ui/Icons";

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
    <div className="flex flex-col gap-1.5">
      {label ? (
        <label htmlFor={id} className="text-xs font-medium text-muted">
          {label}
        </label>
      ) : null}
      <div className="relative">
        <select
          ref={ref}
          id={id}
          className={cn(
            "h-9 w-full appearance-none rounded-xl border border-subtle bg-canvas pr-8 pl-3 text-sm text-ink transition-colors focus:border-strong focus:outline-none disabled:opacity-50",
            className,
          )}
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
