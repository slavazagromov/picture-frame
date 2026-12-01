import type { PhotoCaption } from '#lib/api/types.gen.js';

/** "July 2019 · Gulf Shores, United States"; empty when there is nothing to show. */
export function formatPhotoCaption(c: PhotoCaption | null | undefined, locale: string): string {
	if (!c) return '';
	const parts: string[] = [];
	const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(c.taken ?? '');
	if (m) {
		// Built in UTC and formatted in UTC so the calendar date never shifts.
		const d = new Date(Date.UTC(+m[1], +m[2] - 1, +m[3]));
		try {
			parts.push(
				new Intl.DateTimeFormat(locale, { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(
					d
				)
			);
		} catch {
			parts.push(m[1]);
		}
	}
	if (c.place?.trim()) parts.push(c.place.trim());
	return parts.join(' · ');
}
