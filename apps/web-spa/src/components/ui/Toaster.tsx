import { Toaster as SonnerToaster } from 'sonner';
import { useUiStore } from '../../store/ui-store';

export function Toaster() {
  const { theme } = useUiStore();

  return (
    <SonnerToaster
      theme={theme}
      position="bottom-right"
      closeButton
      duration={4500}
      toastOptions={{
        style: {
          background: 'var(--erp-toast-bg)',
          color: 'var(--erp-toast-ink)',
          borderColor: 'var(--erp-toast-border)',
          boxShadow: 'var(--shadow-toast)',
        },
        classNames: {
          toast:
            'erp-toast font-sans rounded-md border border-toast-border bg-toast-bg text-toast-ink shadow-[var(--shadow-toast)] text-xs',
          title: 'font-medium text-toast-ink',
          description: 'text-toast-muted',
          closeButton:
            'border border-toast-border bg-toast-bg text-toast-muted hover:text-toast-ink',
        },
      }}
    />
  );
}
