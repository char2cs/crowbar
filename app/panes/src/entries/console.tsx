import { bootPane } from './pane/pane-boot'
import { ConsolePaneMount } from './pane/console-pane-mount'

const { client, container } = bootPane('core.console')
new ConsolePaneMount(container, client).start()
client.register()
