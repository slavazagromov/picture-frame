import { describe, it, expect } from 'vitest';
import { formatPhotoCaption } from './photoCaption';

describe('formatPhotoCaption', () => {
	it('joins month-year and place', () => {
		expect(formatPhotoCaption({ taken: '2019-07-04', place: 'Gulf Shores, United States' }, 'en-US')).toBe(
			'July 2019 · Gulf Shores, United States'
		);
	});
	it('localizes the month', () => {
		expect(formatPhotoCaption({ taken: '2019-07-04' }, 'ru-RU')).toMatch(/2019/);
		expect(formatPhotoCaption({ taken: '2019-07-04' }, 'ru-RU')).not.toMatch(/July/);
	});
	it('does not shift the date across time zones', () => {
		expect(formatPhotoCaption({ taken: '2020-01-01' }, 'en-US')).toBe('January 2020');
	});
	it('shows place alone and handles empty input', () => {
		expect(formatPhotoCaption({ place: 'Paris, France' }, 'en-US')).toBe('Paris, France');
		expect(formatPhotoCaption({}, 'en-US')).toBe('');
		expect(formatPhotoCaption(null, 'en-US')).toBe('');
	});
	it('ignores a malformed date', () => {
		expect(formatPhotoCaption({ taken: 'yesterday', place: 'Rome' }, 'en-US')).toBe('Rome');
	});
});
