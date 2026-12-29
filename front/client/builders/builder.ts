export interface Builder<T extends object = object> {
	build(): T
}

export type Translate = (key: string) => string
export type Href = (path?: string, changes?: Record<string, string | null>) => string
