import { bootPane } from './pane/pane-boot'
import { ConsolePaneMount } from './pane/console-pane-mount'
import { startHostStatus } from '@/features/hosts/lib/probe/host-status'

const { client, container } = bootPane('core.console')
new ConsolePaneMount(container, client).start()
startHostStatus()
client.register()
