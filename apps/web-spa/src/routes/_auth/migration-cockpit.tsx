import { createFileRoute } from '@tanstack/react-router';
import { MigrationCockpitWorkspace } from '../../features/migration/MigrationCockpitWorkspace';

export const Route = createFileRoute('/_auth/migration-cockpit')({
  component: MigrationCockpitPage,
});

function MigrationCockpitPage() {
  return <MigrationCockpitWorkspace />;
}
