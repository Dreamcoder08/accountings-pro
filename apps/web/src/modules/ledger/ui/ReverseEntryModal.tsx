import { useEffect, useState, type FormEvent } from "react";
import type { JournalEntry } from "@/modules/ledger/model/ledger";
import { formatCents } from "@/shared/lib/format";
import { BUTTON_VARIANT, Button } from "@/shared/ui/Button";
import { RotateCcwIcon } from "@/shared/ui/Icons";
import { Input } from "@/shared/ui/Input";
import { Modal } from "@/shared/ui/Modal";

export interface ReverseEntryModalProps {
  entry: JournalEntry | null;
  submitting: boolean;
  onClose: () => void;
  onConfirm: (entry: JournalEntry, reason: string) => Promise<void>;
}

export function ReverseEntryModal({
  entry,
  submitting,
  onClose,
  onConfirm,
}: Readonly<ReverseEntryModalProps>) {
  const [reason, setReason] = useState("");

  useEffect(() => {
    if (entry) {
      setReason("");
    }
  }, [entry]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!entry) {
      return;
    }
    await onConfirm(entry, reason);
  }

  return (
    <Modal
      open={entry !== null}
      onClose={onClose}
      title="Reverse Posted Journal Entry"
      description="Posted entries are immutable and never deleted. Reversal creates a compensating entry with swapped debits and credits."
      maxWidthClass="max-w-md"
    >
      {entry ? (
        <form onSubmit={handleSubmit} className="flex flex-col gap-4">
          <div className="rounded-xl border border-subtle bg-background p-3 text-xs">
            <div className="flex items-center justify-between gap-2">
              <span className="font-mono font-semibold text-foreground">
                {entry.reference}
              </span>
              <span className="font-mono font-semibold tabular-nums text-foreground">
                {formatCents(entry.totalDebitCents, entry.currency)}
              </span>
            </div>
            <p className="mt-1 text-faint">
              Period {entry.period} · {entry.lines.length} ledger lines
            </p>
          </div>

          <Input
            id="reversal-reason"
            label="Reversal Reason (optional)"
            value={reason}
            onChange={(event) => setReason(event.target.value)}
            placeholder="e.g. Duplicate invoice accrual or wrong period"
            hint="Recorded in the reversing entry's provenance audit trail."
          />

          <div className="flex items-center justify-end gap-2 border-t border-subtle pt-4">
            <Button
              variant={BUTTON_VARIANT.GHOST}
              onClick={onClose}
              disabled={submitting}
            >
              Cancel
            </Button>
            <Button
              type="submit"
              variant={BUTTON_VARIANT.DANGER}
              disabled={submitting}
            >
              <RotateCcwIcon size={14} />
              <span>{submitting ? "Reversing..." : "Confirm Reversal"}</span>
            </Button>
          </div>
        </form>
      ) : null}
    </Modal>
  );
}
