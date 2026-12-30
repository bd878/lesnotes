import trace from '../utils/trace'

async function status(ctx) {
	ctx.body = 'ok\n';
	ctx.status = 200;
}

export default trace(status);
