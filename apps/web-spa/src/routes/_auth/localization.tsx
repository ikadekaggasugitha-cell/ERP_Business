import { createFileRoute } from '@tanstack/react-router';
import { LocalizationWorkspace } from '../../features/platform/LocalizationWorkspace';

export const Route = createFileRoute('/_auth/localization')({
  component: LocalizationPage,
});

function LocalizationPage() {
  return <LocalizationWorkspace />;
}
