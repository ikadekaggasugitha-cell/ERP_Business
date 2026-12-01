export const MOVEMENT_BADGE_TONE: Record<string, 'success' | 'danger' | 'warning'> = {
  Receipt: 'success',
  Issue: 'danger',
  Adjustment: 'warning',
};

export const RESERVATION_BADGE_TONE: Record<string, 'warning' | 'success' | 'neutral'> = {
  Reserved: 'warning',
  Consumed: 'success',
  Released: 'neutral',
};
