import { Button } from '../../components/ui/Button';
import { Input } from '../../components/ui/Input';
import type { JournalEntryDto } from './journals-types';

export interface JournalActionDialogsProps {
  entry: JournalEntryDto;
  isId: boolean;
  confirmDeleteOpen: boolean;
  isDeleting: boolean;
  onConfirmDelete: () => void;
  onCancelDelete: () => void;
  reversePromptOpen: boolean;
  reverseReason: string;
  onReverseReasonChange: (value: string) => void;
  isReversing: boolean;
  onConfirmReverse: () => void;
  onCancelReverse: () => void;
}

export function JournalActionDialogs({
  entry,
  isId,
  confirmDeleteOpen,
  isDeleting,
  onConfirmDelete,
  onCancelDelete,
  reversePromptOpen,
  reverseReason,
  onReverseReasonChange,
  isReversing,
  onConfirmReverse,
  onCancelReverse,
}: JournalActionDialogsProps) {
  return (
    <>
      {confirmDeleteOpen ? (
        <div className="rounded-xl border border-rose-200 bg-rose-50/90 p-3 text-xs dark:border-rose-800/70 dark:bg-rose-950/50">
          <p className="font-semibold text-rose-800 dark:text-rose-200">
            {isId
              ? `Hapus permanen draf jurnal ${entry.journalNo}?`
              : `Permanently delete draft journal ${entry.journalNo}?`}
          </p>
          <div className="mt-2.5 flex items-center gap-2">
            <Button
              variant="danger"
              size="xs"
              isLoading={isDeleting}
              onClick={onConfirmDelete}
            >
              {isId ? 'Ya, Hapus Draf' : 'Yes, Delete Draft'}
            </Button>
            <Button variant="outline" size="xs" onClick={onCancelDelete}>
              {isId ? 'Batal' : 'Cancel'}
            </Button>
          </div>
        </div>
      ) : null}

      {reversePromptOpen ? (
        <div className="rounded-xl border border-amber-200 bg-amber-50/80 p-3 text-xs dark:border-amber-800/70 dark:bg-amber-950/40">
          <p className="font-semibold text-amber-900 dark:text-amber-200">
            {isId
              ? `Konfirmasi Pembalikan Jurnal ${entry.journalNo}`
              : `Confirm Reversal of ${entry.journalNo}`}
          </p>
          <p className="mt-0.5 text-amber-800/80 dark:text-amber-300/80">
            {isId
              ? 'Sistem akan membuat jurnal pembalik bernilai berlawanan dengan If-Match optimistik.'
              : 'Creates an offsetting reversal journal entry guarded by optimistic concurrency.'}
          </p>
          <div className="mt-2.5 space-y-2">
            <Input
              value={reverseReason}
              onChange={(e) => onReverseReasonChange(e.target.value)}
              placeholder={
                isId ? 'Alasan pembalikan (opsional)...' : 'Reversal reason (optional)...'
              }
              aria-label={isId ? 'Alasan pembalikan jurnal' : 'Journal reversal reason'}
            />
            <div className="flex items-center gap-2">
              <Button
                variant="danger"
                size="xs"
                isLoading={isReversing}
                onClick={onConfirmReverse}
              >
                {isId ? 'Konfirmasi Balik Jurnal' : 'Confirm Reverse'}
              </Button>
              <Button variant="outline" size="xs" onClick={onCancelReverse}>
                {isId ? 'Batal' : 'Cancel'}
              </Button>
            </div>
          </div>
        </div>
      ) : null}
    </>
  );
}
