import Config from 'config';

async function expireToken(ctx, next) {
	ctx.log.info("--> expireToken")

	ctx.set({"Set-Cookie": "token=; Expires=0; Max-Age=0; HttpOnly; Path=/; Secure; Domain=" + `${Config.get("domain")}`})
	ctx.set({"Clear-Site-Data": "cookies"})
	await next()

	ctx.log.info("<-- expireToken")
}

export default expireToken;
