export interface Builder<T extends object = object> {
	build(): T
}

export type Translate = (key: string) => string
