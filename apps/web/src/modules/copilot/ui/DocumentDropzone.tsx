import { useRef, useState, type ChangeEvent, type DragEvent } from "react";
import type { CopilotIngestRequest } from "@/modules/copilot/model/copilot";
import { cn } from "@/shared/lib/cn";
import { BUTTON_SIZE, BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { FileTextIcon, SparklesIcon, UploadIcon } from "@/shared/ui/Icons";

export interface DocumentDropzoneProps {
  disabled: boolean;
  onIngestDocument: (payload: CopilotIngestRequest) => Promise<void>;
  onError: (message: string) => void;
}

const ACCEPTED_EXTENSIONS = [".csv", ".json", ".txt", ".xml"] as const;

const SAMPLE_INVOICE: CopilotIngestRequest = {
  fileName: "invoice-aws-dec2026.csv",
  mimeType: "text/csv",
  content: [
    "date,vendor,description,account_hint,amount,currency",
    "2026-12-15,Amazon Web Services,December 2026 production cloud infrastructure,5201,1840.00,USD",
  ].join("\n"),
  notes: "Monthly cloud hosting bill for production cluster",
};

function hasSupportedExtension(fileName: string): boolean {
  const lower = fileName.trim().toLowerCase();
  return ACCEPTED_EXTENSIONS.some((ext) => lower.endsWith(ext));
}

export function DocumentDropzone({
  disabled,
  onIngestDocument,
  onError,
}: Readonly<DocumentDropzoneProps>) {
  const [dragging, setDragging] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

  async function processFile(file: File) {
    if (!hasSupportedExtension(file.name)) {
      onError(
        `Unsupported file "${file.name}". Upload a .csv, .json, .txt, or .xml document.`,
      );
      return;
    }

    const content = await file.text();
    if (content.trim().length === 0) {
      onError(`"${file.name}" is empty and cannot be ingested.`);
      return;
    }

    await onIngestDocument({
      fileName: file.name,
      mimeType: file.type || undefined,
      content,
    });
  }

  function handleDragOver(event: DragEvent<HTMLDivElement>) {
    event.preventDefault();
    if (!disabled) {
      setDragging(true);
    }
  }

  function handleDragLeave(event: DragEvent<HTMLDivElement>) {
    event.preventDefault();
    setDragging(false);
  }

  async function handleDrop(event: DragEvent<HTMLDivElement>) {
    event.preventDefault();
    setDragging(false);
    if (disabled) {
      return;
    }
    const file = event.dataTransfer.files[0];
    if (file) {
      await processFile(file);
    }
  }

  async function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    event.target.value = "";
    if (file) {
      await processFile(file);
    }
  }

  return (
    <div
      data-slot="document-dropzone"
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={(event) => void handleDrop(event)}
      className={cn(
        "rounded-2xl border border-dashed p-4 shadow-card transition-colors",
        dragging
          ? "border-accent bg-accent-soft"
          : "border-strong bg-card/85 hover:border-accent/60",
      )}
    >
      <input
        ref={fileInputRef}
        type="file"
        accept=".csv,.json,.txt,.xml,text/csv,application/json,text/plain,application/xml"
        onChange={(event) => void handleFileChange(event)}
        className="hidden"
        aria-label="Upload invoice or bank statement document"
      />

      <div className="flex flex-col items-start justify-between gap-3 sm:flex-row sm:items-center">
        <div className="flex items-start gap-3 text-left">
          <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-subtle bg-background text-accent">
            <UploadIcon size={16} />
          </div>
          <div>
            <p className="text-xs font-semibold text-foreground">
              Document Ingestion Dropzone
            </p>
            <p className="mt-0.5 text-xs text-muted-foreground">
              Drop a <span className="font-mono">.csv</span>,{" "}
              <span className="font-mono">.json</span>,{" "}
              <span className="font-mono">.txt</span>, or{" "}
              <span className="font-mono">.xml</span> invoice/receipt to extract
              a balanced draft with provenance.
            </p>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant={BUTTON_VARIANT.SECONDARY}
            size={BUTTON_SIZE.SM}
            disabled={disabled}
            onClick={() => fileInputRef.current?.click()}
          >
            <FileTextIcon size={13} />
            <span>Choose File</span>
          </Button>
          <Button
            variant={BUTTON_VARIANT.AI}
            size={BUTTON_SIZE.SM}
            disabled={disabled}
            onClick={() => void onIngestDocument(SAMPLE_INVOICE)}
          >
            <SparklesIcon size={13} />
            <span>Try Sample Invoice</span>
          </Button>
        </div>
      </div>
    </div>
  );
}
