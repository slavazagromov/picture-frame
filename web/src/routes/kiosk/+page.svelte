<script lang="ts">
	import { Heartbeat } from '#lib/heartbeat.js';
	import { getSSEContext } from '#lib/sse.svelte.js';
	import { reloadOnBackendVersionChange } from '#lib/versionReload.svelte.js';
	import { onMount } from 'svelte';
	import Images from './components/Images.svelte';
	import Overlay from './components/Overlay.svelte';
	import PhotoCaption from './components/PhotoCaption.svelte';

	const sse = getSSEContext();

	onMount(() => {
		const heartbeat = new Heartbeat();
		heartbeat.start();
		return () => heartbeat.stop();
	});

	// Reload onto the new bundle after a self-update swaps the binary.
	reloadOnBackendVersionChange(() => sse.kiosk?.version);
</script>

{#if sse.ready}
	<div class="h-screen w-screen overflow-hidden">
		<Images />
		<Overlay />
		<PhotoCaption />
	</div>
{:else}
	<div class="h-screen w-screen overflow-hidden bg-black"></div>
{/if}
