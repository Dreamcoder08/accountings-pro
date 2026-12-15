import type { SVGProps } from "react";

export interface IconProps extends SVGProps<SVGSVGElement> {
  size?: number;
}

function BaseIcon({ size = 16, children, ...props }: Readonly<IconProps>) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={1.5}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...props}
    >
      {children}
    </svg>
  );
}

export function SparklesIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M12 3l1.8 4.9L19 9.7l-4.9 1.8L12 16.5l-1.8-5-5.2-1.8 5.2-1.8L12 3z" />
      <path d="M19 15l.9 2.1L22 18l-2.1.9L19 21l-.9-2.1L16 18l2.1-.9L19 15z" />
    </BaseIcon>
  );
}

export function CommandIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M18 3a3 3 0 0 0-3 3v12a3 3 0 0 0 3 3 3 3 0 0 0 3-3 3 3 0 0 0-3-3H6a3 3 0 0 0-3 3 3 3 0 0 0 3 3 3 3 0 0 0 3-3V6a3 3 0 0 0-3-3 3 3 0 0 0-3 3 3 3 0 0 0 3 3h12a3 3 0 0 0 3-3 3 3 0 0 0-3-3z" />
    </BaseIcon>
  );
}

export function SidebarIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <rect width="18" height="18" x="3" y="3" rx="2.5" />
      <path d="M9 3v18" />
    </BaseIcon>
  );
}

export function BookOpenIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M2 5.5A2.5 2.5 0 0 1 4.5 3H10a2 2 0 0 1 2 2v16a2 2 0 0 0-2-2H4.5A2.5 2.5 0 0 1 2 16.5v-11z" />
      <path d="M22 5.5A2.5 2.5 0 0 0 19.5 3H14a2 2 0 0 0-2 2v16a2 2 0 0 1 2-2h5.5a2.5 2.5 0 0 0 2.5-2.5v-11z" />
    </BaseIcon>
  );
}

export function ScaleIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M12 3v18" />
      <path d="M5 7h14" />
      <path d="M3 14l2-7 2 7a2.5 2.5 0 0 1-4 0z" />
      <path d="M17 14l2-7 2 7a2.5 2.5 0 0 1-4 0z" />
      <path d="M8 21h8" />
    </BaseIcon>
  );
}

export function LayoutGridIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <rect width="7" height="7" x="3" y="3" rx="1.5" />
      <rect width="7" height="7" x="14" y="3" rx="1.5" />
      <rect width="7" height="7" x="14" y="14" rx="1.5" />
      <rect width="7" height="7" x="3" y="14" rx="1.5" />
    </BaseIcon>
  );
}

export function PlusIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M12 5v14" />
      <path d="M5 12h14" />
    </BaseIcon>
  );
}

export function TrashIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M3 6h18" />
      <path d="M8 6V4a1.5 1.5 0 0 1 1.5-1.5h5A1.5 1.5 0 0 1 16 4v2" />
      <path d="M19 6l-1 13.5a2 2 0 0 1-2 1.5H8a2 2 0 0 1-2-1.5L5 6" />
      <path d="M10 11v6" />
      <path d="M14 11v6" />
    </BaseIcon>
  );
}

export function EditIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M12 20h9" />
      <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z" />
    </BaseIcon>
  );
}

export function CheckIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M20 6L9 17l-5-5" />
    </BaseIcon>
  );
}

export function AlertCircleIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <circle cx="12" cy="12" r="9" />
      <path d="M12 8v4" />
      <path d="M12 16h.01" />
    </BaseIcon>
  );
}

export function SendIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M22 2L11 13" />
      <path d="M22 2l-7 20-4-9-9-4 20-7z" />
    </BaseIcon>
  );
}

export function SunIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2" />
      <path d="M12 20v2" />
      <path d="M4.93 4.93l1.41 1.41" />
      <path d="M17.66 17.66l1.41 1.41" />
      <path d="M2 12h2" />
      <path d="M20 12h2" />
      <path d="M6.34 17.66l-1.41 1.41" />
      <path d="M19.07 4.93l-1.41 1.41" />
    </BaseIcon>
  );
}

export function MoonIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M21 12.79A9 9 0 1 1 11.21 3a7 7 0 0 0 9.79 9.79z" />
    </BaseIcon>
  );
}

export function SearchIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <circle cx="11" cy="11" r="7" />
      <path d="M20 20l-3.5-3.5" />
    </BaseIcon>
  );
}

export function ArrowRightIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M5 12h14" />
      <path d="M13 6l6 6-6 6" />
    </BaseIcon>
  );
}

export function ChevronDownIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M6 9l6 6 6-6" />
    </BaseIcon>
  );
}

export function XIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M18 6L6 18" />
      <path d="M6 6l12 12" />
    </BaseIcon>
  );
}

export function ActivityIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M22 12h-4l-3 9-6-18-3 9H2" />
    </BaseIcon>
  );
}

export function LayersIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M12 2L2 7l10 5 10-5-10-5z" />
      <path d="M2 17l10 5 10-5" />
      <path d="M2 12l10 5 10-5" />
    </BaseIcon>
  );
}

export function HomeIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M3 10.5L12 3l9 7.5" />
      <path d="M5 9.5V20a1 1 0 0 0 1 1h4.5v-5.5a1.5 1.5 0 0 1 3 0V21H18a1 1 0 0 0 1-1V9.5" />
    </BaseIcon>
  );
}

export function ShieldAlertIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M12 3l7 3v5c0 5-3.5 8.5-7 10-3.5-1.5-7-5-7-10V6l7-3z" />
      <path d="M12 8v4" />
      <path d="M12 16h.01" />
    </BaseIcon>
  );
}

export function ShieldCheckIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M12 3l7 3v5c0 5-3.5 8.5-7 10-3.5-1.5-7-5-7-10V6l7-3z" />
      <path d="M9 12l2 2 4-4" />
    </BaseIcon>
  );
}

export function RotateCcwIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M3 12a9 9 0 1 0 3-6.7L3 8" />
      <path d="M3 3v5h5" />
    </BaseIcon>
  );
}

export function LockIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <rect width="16" height="10" x="4" y="11" rx="2" />
      <path d="M8 11V7a4 4 0 0 1 8 0v4" />
    </BaseIcon>
  );
}

export function UnlockIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <rect width="16" height="10" x="4" y="11" rx="2" />
      <path d="M8 11V7a4 4 0 0 1 7.6-1.7" />
    </BaseIcon>
  );
}

export function UploadIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M12 15V4" />
      <path d="M7 9l5-5 5 5" />
      <path d="M4 16v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2" />
    </BaseIcon>
  );
}

export function FileTextIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M14 2H7a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V7z" />
      <path d="M14 2v5h5" />
      <path d="M9 13h6" />
      <path d="M9 17h4" />
    </BaseIcon>
  );
}

export function RefreshIcon(props: Readonly<IconProps>) {
  return (
    <BaseIcon {...props}>
      <path d="M21 12a9 9 0 0 0-15.5-6.3L3 8" />
      <path d="M3 3v5h5" />
      <path d="M3 12a9 9 0 0 0 15.5 6.3L21 16" />
      <path d="M21 21v-5h-5" />
    </BaseIcon>
  );
}
