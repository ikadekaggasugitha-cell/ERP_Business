import { createFileRoute } from '@tanstack/react-router';
import { NotificationsWorkspace } from '../../features/platform/NotificationsWorkspace';

export const Route = createFileRoute('/_auth/notifications')({
  component: NotificationsPage,
});

function NotificationsPage() {
  return <NotificationsWorkspace />;
}
