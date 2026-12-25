import { createFileRoute } from '@tanstack/react-router';
import { OutputWorkspace } from '../../features/output/OutputWorkspace';

export const Route = createFileRoute('/_auth/output-management')({
  component: OutputManagementPage,
});

function OutputManagementPage() {
  return <OutputWorkspace />;
}
