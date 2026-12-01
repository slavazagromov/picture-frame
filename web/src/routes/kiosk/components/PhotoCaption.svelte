<script lang="ts">
	import { getSSEContext } from '#lib/sse.svelte.js';
	import { formatPhotoCaption } from './photoCaption';

	// Small "when · where" caption for synced (Immich) photos. It follows the
	// slide the server announced; it does not touch the crossfade itself.
	const sse = getSSEContext();

	let hidden = $derived(sse.kiosk?.hide_photo_info ?? false);
	let locale = $derived(sse.kiosk?.locale || 'en-US');
	let atTop = $derived((sse.kiosk?.overlay_position || 'bottom-left').startsWith('top'));
	let lines = $derived(
		(sse.image?.captions ?? [])
			.map((c) => formatPhotoCaption(c, locale))
			.filter((s, i, all) => s !== '' && all.indexOf(s) === i)
	);
</script>

{#if !hidden && lines.length}
	<div
		data-testid="kiosk-photo-caption"
		class={[
			'pointer-events-none fixed right-0 px-15 text-right text-xl font-medium tracking-wide text-kiosk-fg/90 text-shadow-lg/40',
			atTop ? 'bottom-0 pb-8' : 'top-0 pt-8'
		]}
	>
		{#each lines as line (line)}
			<div>{line}</div>
		{/each}
	</div>
{/if}
