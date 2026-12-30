import type { Comment, Message, MessagesList, SearchMessagesList, Translation, User } from '../api/models'
import type { Href, Translate } from '../builders/builder'
import type MessageFeaturesBuilder from '../builders/messageFeaturesBuilder'
import type MessageNavigationBuilder from '../builders/messageNavigationBuilder'
import type { IDLimitOffset, MessageWithFilesMime } from './index'

export interface State {
	href: Href
	translate: Translate
	lang: string
	theme: string
	fontSize: string
	token?: string
	me?: User
	session?: { expired: boolean }
	isAuthed: boolean
	isOwner?: boolean
	isTreeOwner?: boolean
	error?: string

	nav: "" | "files" | "comments" | "trans"
	trans: { lang: string, mode: string }
	cwd: IDLimitOffset
	leaves: IDLimitOffset[]
	tree?: MessagesList
	search: { query: string, id: number, name: string }
	list?: SearchMessagesList

	messageID: number
	messageName: string
	parentName: string
	message?: MessageWithFilesMime
	messagePath?: Message[]
	messageFeatures?: MessageFeaturesBuilder
	messageNavigation?: MessageNavigationBuilder
	comments?: Comment[]
	translation?: Translation

	newNoteHref?: string
	messageEditHref?: string
	editHrefRedirect?: string
	deleteRedirectUrl?: string
}

export interface Context {
	state: State
	params: Record<string, string>
	query: Record<string, string>
	path: string
	search: string
	request: { search: string, body: Record<string, any> }
	userAgent: { isMobile: boolean }
	cookies: { get(name: string): string | undefined }
	acceptsLanguages(languages: string[]): string | false
	router: { url(name: string, params: object, options: object): string }
	log: { debug(...args: unknown[]): void, info(...args: unknown[]): void, error(...args: unknown[]): void }
	body: unknown
	status: number
	redirect(url: string): void
	set(headers: Record<string, string>): void
}
