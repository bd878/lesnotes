import {unlink, readdir, stat, rm} from "node:fs/promises";
import ts from "typescript";
import Config from "config";
import path from "node:path";
import esbuild from 'esbuild';
import postcss from 'esbuild-postcss';

/*remove stale files except favicon.ico*/
const files = await readdir('publicru', {withFileTypes: true});
for (const file of files) {
	const st = await stat('publicru/' + file.name)
	if (st.isDirectory()) {
		await rm('publicru/' + file.name, { recursive: true, force: true })
	}

	const ext = path.extname(file.name)
	if (ext == ".js" || ext == ".css" || ext == ".map") {
		await unlink('publicru/' + file.name)
	}
}

let ctx = await esbuild.context({
	entryPoints: [
		'client/gui/components/content/contentScript.ts',
		'client/gui/pages/messageEdit/messageEditScript.ts',
		'client/gui/components/messagesTree/messagesTreeScript.ts',
		'client/gui/styles/styles.css'
	],
	entryNames: '[dir]/[name]',
	define: {
		BACKEND_URL: '"' + Config.get("domain") + '"',
		PUBLIC_USER_ID: Config.get("public_user_id"),
		ENV: '"' + Config.get("env") + '"',
		HTTPS: '"' + Config.get("https") + '"',
		LIMIT: "24"
	},
	sourcemap: true,
	bundle: true,
	splitting: true,
	outdir: "publicru",
	format: 'esm',
	outbase: 'client/gui/',
	logLevel: "debug",
	plugins: [postcss()]
})

await ctx.watch()
if (Config.get("env") != "development") {
	await ctx.dispose()
}