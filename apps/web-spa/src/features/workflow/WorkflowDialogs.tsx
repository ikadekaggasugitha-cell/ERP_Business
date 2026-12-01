import { ShieldAlert } from 'lucide-react';
import { AppDialog } from '@/components/ui/AppDialog';
import { Button } from '@/components/ui/Button';
import { FormField } from '@/components/ui/FormField';
import { Textarea } from '@/components/ui/Textarea';
import type { WorkflowTask } from './workflow-api';
import type { WorkflowText } from './workflow-i18n';

export interface WorkflowDecisionModalState {
  mode: 'Approve' | 'Reject';
  task: WorkflowTask;
}

interface WorkflowDecisionDialogProps {
  decisionModal: WorkflowDecisionModalState | null;
  decisionComment: string;
  onDecisionCommentChange: (val: string) => void;
  sodAlertMessage: string | null;
  currentUserId: string | undefined;
  isPending: boolean;
  onClose: () => void;
  onConfirm: () => void;
  txt: WorkflowText;
}

export function WorkflowDecisionDialog({
  decisionModal,
  decisionComment,
  onDecisionCommentChange,
  sodAlertMessage,
  currentUserId,
  isPending,
  onClose,
  onConfirm,
  txt,
}: WorkflowDecisionDialogProps) {
  return (
    <AppDialog
      open={Boolean(decisionModal)}
      onOpenChange={(nextOpen) => {
        if (!nextOpen) onClose();
      }}
      title={decisionModal?.mode === 'Reject' ? txt.rejectTitle : txt.approveTitle}
      description={
        decisionModal
          ? `Document ${decisionModal.task.documentRef} · Task v${decisionModal.task.rowVersion}`
          : undefined
      }
      size="md"
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose} disabled={isPending}>
            {txt.cancel}
          </Button>
          <Button
            variant={decisionModal?.mode === 'Reject' ? 'danger' : 'primary'}
            onClick={onConfirm}
            disabled={isPending}
          >
            {decisionModal?.mode === 'Reject' ? txt.reject : txt.approve}
          </Button>
        </div>
      }
    >
      {decisionModal && (
        <div className="space-y-4">
          {sodAlertMessage && (
            <div
              role="alert"
              className="flex items-center gap-2 rounded-lg border border-rose-500/40 bg-rose-500/10 p-3 text-xs font-medium text-rose-800 dark:text-rose-200"
            >
              <ShieldAlert className="h-4 w-4 shrink-0" />
              <span>{sodAlertMessage}</span>
            </div>
          )}

          {currentUserId && decisionModal.task.createdBy === currentUserId && (
            <div className="rounded-lg border border-amber-500/40 bg-amber-500/10 p-3 text-xs text-amber-800 dark:text-amber-300">
              <div className="flex items-center gap-1.5 font-semibold">
                <ShieldAlert className="h-4 w-4" />
                SoD Guard Warning
              </div>
              <p className="mt-1">{txt.sodBlockedHint}</p>
            </div>
          )}

          <FormField label={txt.decisionCommentLabel} htmlFor="wf-decision-comment">
            <Textarea
              id="wf-decision-comment"
              value={decisionComment}
              onChange={(e) => onDecisionCommentChange(e.target.value)}
              placeholder={
                decisionModal.mode === 'Reject'
                  ? 'Provide clear reason for rejection...'
                  : 'Optional approval note...'
              }
              rows={3}
            />
          </FormField>
        </div>
      )}
    </AppDialog>
  );
}
