import Config from 'config'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

const publicPath = Config.get<string>("public_path")

export const assets = {
	baseURL: "/" + publicPath,
	styles: readFileSync(resolve(Config.get<string>("basedir"), publicPath, 'styles/styles.css'), 'utf8'),
}

export type Assets = typeof assets
