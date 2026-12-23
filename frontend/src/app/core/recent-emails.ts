const KEY = 'ps_recent_emails';

/** Emails that signed in successfully on this browser. Passwords are never stored. */
export function recentEmails(): string[] {
  try {
    const list: unknown = JSON.parse(localStorage.getItem(KEY) ?? '[]');
    return Array.isArray(list) ? list.filter((v) => typeof v === 'string') : [];
  } catch {
    return [];
  }
}

export function rememberEmail(email: string) {
  const value = email.trim().toLowerCase();
  const list = [value, ...recentEmails().filter((v) => v !== value)].slice(0, 5);
  try { localStorage.setItem(KEY, JSON.stringify(list)); } catch { /* storage blocked */ }
}
