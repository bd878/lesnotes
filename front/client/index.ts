import './node_fetch.ts'

import Koa from 'koa';
import pino from 'koa-pino-logger'
import Router from '@koa/router';
import { render } from './rendering/renderer';
import { assets as pageAssets } from './rendering/assets';
import Config from 'config';
import helmet from './handlers/helmet';
import errors from './handlers/errors';
import bodyParser from './handlers/bodyParser';
import useragent from './handlers/useragent';
import favicon from './handlers/favicon';
import etag from './handlers/etag';
import getMe from './handlers/getMe';
import notAuthed from './handlers/notAuthed';
import isAuthed from './handlers/isAuthed';
import authed from './handlers/authed';
import noCache from './handlers/noCache';
import loadTree from './handlers/loadTree';
import messageFeatures from './handlers/messageFeatures'
import loadFiles from './handlers/loadFiles';
import loadMessage from './handlers/loadMessage';
import formatTextarea from './handlers/formatTextarea';
import formatView from './handlers/formatView';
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
import loadParentMessage from './handlers/loadParentMessage';
import searchMessages from './handlers/searchMessages';
import messagePath from './handlers/messagePath';
import newRootNoteHref from './handlers/newRootNoteHref';
import newChildNoteHref from './handlers/newChildNoteHref';
import messageEditHref from './handlers/messageEditHref';
import searchMessageEditHref from './handlers/searchMessageEditHref';
import editHrefRedirect from './handlers/editHrefRedirect';
import deleteRedirectUrl from './handlers/deleteRedirectUrl';
import messageParentName from './handlers/messageParentName';
import searchMessageDeleteRedirectUrl from './handlers/searchMessageDeleteRedirectUrl';

import assets from './routes/assets';
import main from './routes/main';
import login from './routes/login';
import signup from './routes/signup';
import home from './routes/home';
import xxx from './routes/xxx';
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

app.context.render = render;
app.context.assets = pageAssets;

// app.use(helmet);
app.use(pino({
	transport: {target: "pino-opentelemetry-transport"},
}));
app.use(errors);
app.use(bodyParser);
app.use(useragent);
app.use(favicon);

router
	.get(`/${Config.get("public_path")}/:path*`, etag, assets)
	.get('/index', ctx => {
		ctx.redirect('/')
		ctx.status = 301
	})
	.get("main",                   "/",                             etag, noCache, getState, notAuthed, main)
	.get("login",                  "/login",                        etag, noCache, getState, notAuthed, login)
	.get("logout",                 "/logout",                       etag, noCache, getState, expireToken, redirectLogin)
	.get("signup",                 "/signup",                       etag, noCache, getState, notAuthed, signup)
	.get("home",                   "/home",                         etag, noCache, getMe, getState, authed, newRootNoteHref, loadTree, loadFiles, home)
	.get("newRootMessage",         "/new",                          etag, noCache, getMe, getState, authed, newRootNoteHref, loadTree, newRootMessage)
	.get("message",                "/messages/:idOrName",           etag, noCache, getMe, getState, authed, newRootNoteHref, loadTree, loadMessage, messageParentName, messagePath, formatView, messageFeatures, rootMessage)
	.get("editMessage",            "/messages/:idOrName/edit",      etag, noCache, getMe, getState, authed, newRootNoteHref, loadTree, loadMessage, messageParentName, messagePath, loadFiles, formatTextarea, messageFeatures, rootMessageEdit)
	.get("status",                 "/status",                       status, noCache, getState)
	.get("search",                 "/search",                       etag, noCache, getMe, getState, newRootNoteHref, searchMessages, searchResult)
	.get("searchMessage",          "/search/:idOrName",             etag, noCache, getMe, getState, newRootNoteHref, searchMessages, loadMessage, messageParentName, messagePath, loadFiles, searchMessageEditHref, searchMessageDeleteRedirectUrl, formatView, messageFeatures, searchMessage)
	.post("doLogin",               "/login",                        etag, getState, doLogin, redirectHome)
	.post("doSignup",              "/signup",                       etag, getState, doSignup, redirectHome)
	.post("doSendMessage",         "/message/send",                 getState, authed, sendMessage)
	.post("doSearch",              "/message/search",               etag, getState, redirectSearch)
	.post("doDeleteMessage",       "/message/delete",               getState, authed, deleteMessage)
	.post("doPublishMessage",      "/message/publish",              getState, authed, publishMessage)
	.post("doPrivateMessage",      "/message/private",              getState, authed, privateMessage)
	.post("doUpdateMessage",       "/message/update",               getState, authed, updateMessage)
	.post("doReorderMessage",      "/message/reorder",              getState, reorderMessage)
	.post("doDeleteTranslation",   "/translation/delete",           getState, authed, deleteTranslation)
	.post("doUpdateTranslation",   "/translation/update",           getState, authed, updateTranslation)
	.post("doSendComment",         "/comment/send",                 getState, sendComment)
	.post("doSendTranslation",     "/translation/send",             getState, authed, sendTranslation)
	.get("publicMessage",          "/:messageOrParentName",         etag, noCache, getMe, getState, loadMessage, messagePath, newChildNoteHref, messageEditHref, deleteRedirectUrl, loadTree, formatView, messageFeatures, treeOrMessage)
	.get("publicMessageTree",      "/:messageOrParentName/tree",    etag, noCache, getMe, getState, loadMessage, messagePath, newChildNoteHref, messageEditHref, deleteRedirectUrl, loadTree, formatView, messageFeatures, messageTree)
	.get("publicMessageEdit",      "/:messageOrParentName/edit",    etag, noCache, getMe, getState, authed, loadMessage, messagePath, newChildNoteHref, editHrefRedirect, loadTree, loadFiles, messageFeatures, formatTextarea, publicMessageEdit)
	.get("newMessage",             "/:messageOrParentName/new",     etag, noCache, getMe, getState, authed, loadMessage, messagePath, newChildNoteHref, loadTree, formatView, newMessage)
	.get("publicChildMessage",    "/:parentName/:messageName",         etag, noCache, getMe, getState, loadMessage, messagePath, newChildNoteHref, messageEditHref, deleteRedirectUrl, loadParentMessage, loadTree, formatView, messageFeatures, publicMessage)
	.get("publicChildMessageEdit",  "/:parentName/:messageName/edit",  etag, noCache, getMe, getState, authed, loadMessage, messagePath, newChildNoteHref, editHrefRedirect, loadTree, loadFiles, messageFeatures, formatTextarea, publicMessageEdit)
	.get("any",                    "/:any*",                        getState, xxx)

app.use(router.routes());

const port = process.env.PORT || Config.get("port") || 8080;
const host = process.env.HOST || Config.get("addr") || "localhost";

app.listen(port, host, () => {
	console.log(`App is listening on ${port} port`)
});
