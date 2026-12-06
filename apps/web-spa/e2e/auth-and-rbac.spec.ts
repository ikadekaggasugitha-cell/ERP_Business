import { expect, test, type Page } from '@playwright/test';

async function loginWithCredentials(page: Page, username: string, password = 'dev1234') {
  await page.goto('/login');
  await page.locator('#username').fill(username);
  await page.locator('#password').fill(password);
  await page.locator('button[type="submit"]').click();
}

test.describe('Authentication, Tiered Admin RBAC & Styling Tokens', () => {
  test('demo login lands on Backoffice dashboard with demo banner and HLD-01 org switcher', async ({
    page,
  }) => {
    await page.goto('/login');
    await page.getByRole('button', { name: /demo/i }).click();

    await expect(page).toHaveURL(/\/$/);
    await expect(
      page.getByRole('status').filter({ hasText: /Mode Demo|Read-Only Demo/i })
    ).toBeVisible();
    await expect(page.getByRole('button', { name: /Entitas|Entity/i })).toContainText('HLD-01');
  });

  test('admin.ho login lands on Admin Portal and resolves legacy CSS variables', async ({
    page,
  }) => {
    await loginWithCredentials(page, 'admin.ho');
    await expect(page).toHaveURL(/\/organizations$/);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

    const resolvedTokens = await page.evaluate(() => {
      const styles = getComputedStyle(document.documentElement);
      return {
        surfaceCard: styles.getPropertyValue('--surface-card').trim(),
        textPrimary: styles.getPropertyValue('--text-primary').trim(),
        borderSubtle: styles.getPropertyValue('--border-subtle').trim(),
      };
    });
    expect(resolvedTokens.surfaceCard).not.toBe('');
    expect(resolvedTokens.textPrimary).not.toBe('');
    expect(resolvedTokens.borderSubtle).not.toBe('');
  });

  test('admin.finance accesses all 3 portals and persists session across page reload', async ({
    page,
  }) => {
    await loginWithCredentials(page, 'admin.finance');
    await expect(page).toHaveURL(/\/$/);

    const portalTabs = page.getByRole('tablist', { name: /Portal/i });
    await expect(portalTabs.getByRole('tab')).toHaveCount(3);

    await page.reload();
    await expect(page).toHaveURL(/\/$/);
    await expect(portalTabs.getByRole('tab')).toHaveCount(3);
  });

  test('viewer accesses /currency and gets 403 restricted alert on /treasury', async ({
    page,
  }) => {
    await loginWithCredentials(page, 'viewer');
    await expect(page).toHaveURL(/\/$/);

    await page.goto('/currency');
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

    await page.goto('/treasury');
    await expect(
      page.getByRole('alert').filter({ hasText: /403|Ditolak|Restricted/i })
    ).toBeVisible();
  });
});
