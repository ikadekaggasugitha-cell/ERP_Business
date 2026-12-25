import { createFileRoute } from '@tanstack/react-router';
import { NumberRangesWorkspace } from '../../features/jobs/NumberRangesWorkspace';

export const Route = createFileRoute('/_auth/number-ranges')({
  component: NumberRangesPage,
});

function NumberRangesPage() {
  return <NumberRangesWorkspace />;
}
