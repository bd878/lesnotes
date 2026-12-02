import Config from 'config';
import favicon from 'koa-favicon';

export default favicon(`${Config.get("public_path")}/favicon.ico`);
