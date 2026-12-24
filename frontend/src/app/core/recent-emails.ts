// Keep key
const KEY = 'ps_recent_emails';

/** Emails that signed in successfully on this browser. Passwords are never stored. */
export function recentEmails(): string[] {
  try {
    // Keep list
    const list: unknown = JSON.parse(localStorage.getItem(KEY) ?? '[]');

    // Return the result
    return Array.isArray(list) ? list.filter((v) => typeof v === 'string') : [];
  } catch {
    // Return the result
    return [];
  }
}

export function rememberEmail(email: string) {
  // Keep value
  const value = email.trim().toLowerCase();

  // Keep list
  const list = [value, ...recentEmails().filter((v) => v !== value)].slice(0, 5);
  try { localStorage.setItem(KEY, JSON.stringify(list)); } catch { /* storage blocked */ }
}
