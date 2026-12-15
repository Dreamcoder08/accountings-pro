import { cva } from "class-variance-authority";
import type { HTMLAttributes } from "react";
import { cn } from "@/shared/lib/cn";

export const skeletonVariants = cva("animate-pulse rounded-xl bg-subtle-fill");

export function Skeleton({
  className,
  ...props
}: Readonly<HTMLAttributes<HTMLDivElement>>) {
  return (
    <div
      data-slot="skeleton"
      className={cn(skeletonVariants(), className)}
      {...props}
    />
  );
}
