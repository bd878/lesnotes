import readMessages from './readMessages';
import readCommentJson from './readCommentJson';
import readMessagesJson from './readMessagesJson';
import readTreeJson from './readTreeJson';
import readTranslationJson from './readTranslationJson';
import deleteTranslationJson from './deleteTranslationJson';
import readPathJson from './readPathJson';
import readBatchMessagesJson from './readBatchMessagesJson';
import readMessage from './readMessage';
import readMessageJson from './readMessageJson';
import searchMessagesJson from './searchMessagesJson';
import sendMessageJson from './sendMessageJson';
import sendMessage from './sendMessage';
import sendTranslationJson from './sendTranslationJson';
import sendCommentJson from './sendCommentJson';
import updateMessage from './updateMessage';
import updateMessageJson from './updateMessageJson';
import updateTranslationJson from './updateTranslationJson';
import reorderMessageJson from './reorderMessageJson';
import updateCommentJson from './updateCommentJson';
import listFilesJson from './listFilesJson';
import listCommentsJson from './listCommentsJson';
import listTranslationsJson from './listTranslationsJson';
import deleteMessage from './deleteMessage';
import deleteMessageJson from './deleteMessageJson';
import deleteCommentJson from './deleteCommentJson';
import deleteMessages from './deleteMessages';
import publishMessages from './publishMessages'
import publishMessageJson from './publishMessageJson'
import privateMessages from './privateMessages';
import privateMessageJson from './privateMessageJson';
import privateFileJson from './privateFileJson';
import publishFileJson from './publishFileJson';
import uploadFile from './uploadFile';
import validateMiniappData from './validateMiniappData';
import validateTgAuthData from './validateTgAuthData';
import auth from './auth';
import authJson from './authJson';
import login from './login';
import logout from './logout';
import getMe from './getMe';
import getMeJson from './getMeJson';
import signup from './signup';
import {getFileDownloadUrl} from './api';

export {getFileDownloadUrl}
export default {
	signup,
	login,
	logout,
	auth,
	authJson,
	getMe,
	getMeJson,
	readMessages,
	readCommentJson,
	readMessagesJson,
	readBatchMessagesJson,
	readPathJson,
	readMessageJson,
	readTranslationJson,
	deleteCommentJson,
	deleteTranslationJson,
	updateTranslationJson,
	readMessage,
	listFilesJson,
	listCommentsJson,
	listTranslationsJson,
	sendMessage,
	sendMessageJson,
	sendCommentJson,
	sendTranslationJson,
	updateMessage,
	updateMessageJson,
	updateCommentJson,
	reorderMessageJson,
	deleteMessage,
	deleteMessageJson,
	deleteMessages,
	publishMessages,
	publishMessageJson,
	privateMessages,
	privateMessageJson,
	publishFileJson,
	privateFileJson,
	uploadFile,
	getFileDownloadUrl,
	validateMiniappData,
	validateTgAuthData,
	readTreeJson,
	searchMessagesJson,
}
