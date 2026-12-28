import { readdir, readFile } from 'node:fs/promises'
import path from 'node:path'
import Handlebars from 'handlebars'

// Compile only files under templates/. All request data stays in the runtime.
export default {
	name: 'handlebars',
	setup(build) {
		build.onResolve({ filter: /^gallery:templates$/ }, () => ({
			path: 'templates',
			namespace: 'handlebars',
		}))

		build.onLoad({ filter: /.*/, namespace: 'handlebars' }, async () => {
			const root = path.resolve('templates')
			const watchDirs = [root]
			const watchFiles = []
			const entries = []

			for (const entry of await readdir(root, { recursive: true, withFileTypes: true })) {
				const file = path.join(entry.parentPath, entry.name)
				if (entry.isDirectory()) {
					watchDirs.push(file)
					continue
				}

				if (!entry.isFile() || !entry.name.endsWith('.hbs')) continue

				watchFiles.push(file)
				const name = path.relative(root, file).split(path.sep).join('/').slice(0, -4)
				const source = await readFile(file, 'utf8')

				try {
					const spec = Handlebars.precompile(source)
					entries.push(`[${JSON.stringify(name)}, Handlebars.template(${spec})]`)
				} catch (error) {
					throw new Error(`${file}: ${error.message}`, { cause: error })
				}
			}

			return {
				contents: `import Handlebars from 'handlebars/runtime'
					export default new Map([${entries.join(',\n')}])`,
				resolveDir: root,
				watchDirs,
				watchFiles,
			}
		})
	},
}
