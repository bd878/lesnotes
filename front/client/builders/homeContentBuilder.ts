import Config from 'config';
import ContentBuilder from './contentBuilder'

class HomeContentBuilder extends ContentBuilder {
	scripts              = [`/${Config.get("public_path")}/components/content/contentScript.js`]
}

export default HomeContentBuilder
