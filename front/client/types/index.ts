import type { Message, File } from '../api/models'

interface FileWithMime extends File {
	isDocument: boolean;
	isImage:    boolean;
	isAudio:    boolean;
	isVideo:    boolean;
	isText:     boolean;
	isFile:     boolean;
}

interface SelectedFile extends File {
	isSelected: boolean;
}

interface TreePage {
	id: number
	anchor: number
	before: number
	after: number
}

interface MessageWithFilesMime extends Message {
	files: FileWithMime[];
}

export type { FileWithMime, MessageWithFilesMime, SelectedFile, TreePage }
