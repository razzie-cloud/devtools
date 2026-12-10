// Browser catalogs are independent of the server's translation files.
const catalogs = new Map();
export async function loadMessages(tag) {
  if (catalogs.has(tag)) return catalogs.get(tag);
  try {
    const response = await fetch('/static/' + encodeURIComponent(tag) + '.json');
    if (!response.ok) return {};
    const messages = await response.json();
    if (!messages || Array.isArray(messages) || typeof messages !== 'object' ||
        Object.values(messages).some(value => typeof value !== 'string' || !value.trim())) return {};
    catalogs.set(tag, messages);
    return messages;
  } catch {
    // Source messages remain usable; a later navigation can retry the download.
    return {};
  }
}
