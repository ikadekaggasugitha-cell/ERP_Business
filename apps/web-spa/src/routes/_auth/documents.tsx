import { createFileRoute } from '@tanstack/react-router';
import { DocumentsWorkspace } from '../../features/platform/DocumentsWorkspace';

export const Route = createFileRoute('/_auth/documents')({
  component: DocumentsPage,
});

function DocumentsPage() {
  return <DocumentsWorkspace />;
}
