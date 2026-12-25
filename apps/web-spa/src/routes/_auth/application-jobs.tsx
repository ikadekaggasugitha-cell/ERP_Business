import { createFileRoute } from '@tanstack/react-router';
import { ApplicationJobsWorkspace } from '../../features/jobs/ApplicationJobsWorkspace';

export const Route = createFileRoute('/_auth/application-jobs')({
  component: ApplicationJobsPage,
});

function ApplicationJobsPage() {
  return <ApplicationJobsWorkspace />;
}
