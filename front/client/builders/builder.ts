export interface Builder<T extends object = object> {
	build(): T
}

export interface ScriptsBuilder<T extends object = object> extends Builder<T> {
	readonly scripts: string[]
}

export type Translate = (key: string) => string
