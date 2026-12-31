<script>
	import { page } from '$app/state'
	import { H1, Paragraph } from '#mono-svelte'
</script>

<main>
	<H1>{page.status}</H1>
	<Paragraph center>
		{page.error.message}
	</Paragraph>
</main>
