import './node_fetch.ts'

import { randomUUID } from 'node:crypto'
import Koa from 'koa';
import pino from 'koa-pino-logger'
import Router from '@koa/router';
import Config from 'config';
import errors from './handlers/errors';
import bodyParser from './handlers/bodyParser';
import useragent from './handlers/useragent';
import favicon from './handlers/favicon';
import getMe from './handlers/getMe';
import checkSession from './handlers/checkSession';
import notAuthed from './handlers/notAuthed';
import { desktopOnly, mobileOnly } from './handlers/device';
import authed from './handlers/authed';
import noCache from './handlers/noCache';
import loadTree from './handlers/loadTree';
import messageFeatures from './handlers/messageFeatures'
import loadMessage from './handlers/loadMessage';
import { checkMessageOwnership, checkTreeOwnership } from './handlers/checkOwnership';
import requireMessageOwner from './handlers/requireMessageOwner';
import getState from './handlers/getState';
import expireToken from './handlers/expireToken';
import redirectHome from './handlers/redirectHome';
import redirectSearch from './handlers/redirectSearch';
import redirectLogin from './handlers/redirectLogin';
import doLogin from './handlers/doLogin'
import doSignup from './handlers/doSignup';
import deleteMessage from './handlers/deleteMessage';
import deleteTranslation from './handlers/deleteTranslation';
import updateTranslation from './handlers/updateTranslation';
import publishMessage from './handlers/publishMessage';
import privateMessage from './handlers/privateMessage';
import sendMessage from './handlers/sendMessage';
import updateMessage from './handlers/updateMessage';
import reorderMessage from './handlers/reorderMessage';
import sendComment from './handlers/sendComment';
import sendTranslation from './handlers/sendTranslation';
import searchMessages from './handlers/searchMessages';
import messagePath from './handlers/messagePath';
import newRootNoteHref from './handlers/newRootNoteHref';
import newChildNoteHref from './handlers/newChildNoteHref';
import messageEditHref from './handlers/messageEditHref';
import searchMessageEditHref from './handlers/searchMessageEditHref';
import deleteRedirectUrl from './handlers/deleteRedirectUrl';
import messageParentName from './handlers/messageParentName';
import searchMessageDeleteRedirectUrl from './handlers/searchMessageDeleteRedirectUrl';

import assets from './routes/assets';
import main from './routes/main';
import login from './routes/login';
import signup from './routes/signup';
import home from './routes/home';
import rootMessage from './routes/rootMessage';
import newRootMessage from './routes/newRootMessage';
import rootMessageEdit from './routes/rootMessageEdit';
import publicMessage from './routes/publicMessage';
import newMessage from './routes/newMessage'
import publicMessageEdit from './routes/publicMessageEdit';
import messageTree from './routes/messageTree'
import treeOrMessage from './routes/treeOrMessage';
import searchMessage from './routes/searchMessage';
import searchResult from './routes/searchResult';
import status from './routes/status';

const app = new Koa();
const router = new Router();

app.use(pino({
	genReqId: () => randomUUID(),
	level: process.env.LOG_LEVEL || "info",
	transport: {target: "pino-opentelemetry-transport"},
}));
app.use(errors);
app.use(bodyParser);
app.use(useragent);
app.use(favicon);

router
	.get(`/${Config.get("public_path")}/:path*`, assets)
	.get('/index', ctx => {
		ctx.redirect('/')
		ctx.status = 301
	})
	.get("main",                   "/",                             noCache, checkSession, getState, notAuthed, main)
	.get("login",                  "/login",                        noCache, checkSession, getState, notAuthed, login)
	.get("logout",                 "/logout",                       noCache, getState, expireToken, redirectLogin)
	.get("signup",                 "/signup",                       noCache, checkSession, getState, notAuthed, signup)
	.get("home",                   "/home",                         noCache, getMe, getState, authed, newRootNoteHref, loadTree, checkTreeOwnership, home)
	.get("newRootMessage",         "/new",                          noCache, getMe, getState, authed, newRootNoteHref, desktopOnly(loadTree), desktopOnly(checkTreeOwnership), newRootMessage)
	.get("message",                "/messages/:idOrName",           noCache, getMe, getState, authed, newRootNoteHref, desktopOnly(loadTree), loadMessage, checkMessageOwnership, desktopOnly(checkTreeOwnership), messageParentName, mobileOnly(messagePath), messageFeatures, rootMessage)
	.get("editMessage",            "/messages/:idOrName/edit",      noCache, getMe, getState, authed, newRootNoteHref, loadMessage, checkMessageOwnership, requireMessageOwner, desktopOnly(loadTree), desktopOnly(checkTreeOwnership), messageParentName, mobileOnly(messagePath), messageFeatures, rootMessageEdit)
	.get("status",                 "/status",                       status, noCache, getState)
	.get("search",                 "/search",                       noCache, getMe, getState, newRootNoteHref, searchMessages, searchResult)
	.get("searchMessage",          "/search/:idOrName",             noCache, getMe, getState, newRootNoteHref, desktopOnly(searchMessages), loadMessage, checkMessageOwnership, messageParentName, messagePath, searchMessageEditHref, searchMessageDeleteRedirectUrl, messageFeatures, searchMessage)
	.post("doLogin",               "/login",                        getState, doLogin, redirectHome)
	.post("doSignup",              "/signup",                       getState, doSignup, redirectHome)
	.post("doSendMessage",         "/message/send",                 checkSession, getState, authed, sendMessage)
	.post("doSearch",              "/message/search",               getState, redirectSearch)
	.post("doDeleteMessage",       "/message/delete",               checkSession, getState, authed, deleteMessage)
	.post("doPublishMessage",      "/message/publish",              checkSession, getState, authed, publishMessage)
	.post("doPrivateMessage",      "/message/private",              checkSession, getState, authed, privateMessage)
	.post("doUpdateMessage",       "/message/update",               checkSession, getState, authed, updateMessage)
	.post("doReorderMessage",      "/message/reorder",              getState, reorderMessage)
	.post("doDeleteTranslation",   "/translation/delete",           checkSession, getState, authed, deleteTranslation)
	.post("doUpdateTranslation",   "/translation/update",           checkSession, getState, authed, updateTranslation)
	.post("doSendComment",         "/comment/send",                 getState, sendComment)
	.post("doSendTranslation",     "/translation/send",             checkSession, getState, authed, sendTranslation)
	.get("publicMessage",          "/:messageOrParentName",         noCache, getMe, getState, loadMessage, desktopOnly(loadTree), checkMessageOwnership, desktopOnly(checkTreeOwnership), messagePath, newChildNoteHref, messageEditHref, deleteRedirectUrl, messageFeatures, treeOrMessage)
	.get("publicMessageTree",      "/:messageOrParentName/tree",    noCache, getMe, getState, loadMessage, loadTree, checkMessageOwnership, checkTreeOwnership, messagePath, newChildNoteHref, messageEditHref, deleteRedirectUrl, messageFeatures, messageTree)
	.get("publicMessageEdit",      "/:messageOrParentName/edit",    noCache, getMe, getState, authed, loadMessage, checkMessageOwnership, requireMessageOwner, desktopOnly(loadTree), desktopOnly(checkTreeOwnership), messagePath, newChildNoteHref, messageFeatures, publicMessageEdit)
	.get("newMessage",             "/:messageOrParentName/new",     noCache, getMe, getState, authed, loadMessage, checkMessageOwnership, requireMessageOwner, desktopOnly(loadTree), desktopOnly(checkTreeOwnership), messagePath, newChildNoteHref, newMessage)
	.get("publicChildMessage",    "/:parentName/:messageName",         noCache, getMe, getState, loadMessage, desktopOnly(loadTree), checkMessageOwnership, desktopOnly(checkTreeOwnership), messagePath, newChildNoteHref, messageEditHref, deleteRedirectUrl, messageFeatures, publicMessage)
	.get("publicChildMessageEdit",  "/:parentName/:messageName/edit",  noCache, getMe, getState, authed, loadMessage, checkMessageOwnership, requireMessageOwner, desktopOnly(loadTree), desktopOnly(checkTreeOwnership), messagePath, newChildNoteHref, messageFeatures, publicMessageEdit)

app.use(router.routes());

const port = process.env.PORT || Config.get("port") || 8080;
const host = process.env.HOST || Config.get("addr") || "localhost";

app.listen(port, host, () => {
	console.log(`App is listening on ${port} port`)
});
