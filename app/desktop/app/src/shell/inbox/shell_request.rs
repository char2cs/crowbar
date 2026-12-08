use crate::panes::content::ide_menu::ide_menu_action::IdeMenuAction;
use crate::panes::terminals::link_choice;
use crate::shell::shell_state::host::seat::Seat;
#[derive(Debug, Clone, PartialEq)]
pub(crate) enum ShellRequest {
    Sidebar(Seat, sidebar::Command),
    Startup(startup::Command),
    ResumeClosing,
    NameNextUntitled,
    SaveAbandoned(protocol::PaneId),
    SelectProject(u8),
    Closing(crate::shell::dialogs::unsaved::close_choice::CloseChoice),
    ReloadDiscarding(protocol::PaneId),
    DataChanged,
    Outcome(store::Outcome),
    Command(Seat, keymap::ShellCommand),
    Contextual(Seat, keymap::ContextualCommand),
    KeymapChanged,
    PaneSettingsChanged,
    AppearanceChanged,
    IdeMenuChoice {
        chat: protocol::PaneId,
        action: IdeMenuAction,
    },
    Agent(browseragent::AgentCommand),
    Browse {
        pane: protocol::PaneId,
        event: browserbar::Event,
    },
    Terminal {
        pane: protocol::PaneId,
        event: terminalview::Event,
    },
    TerminalSession {
        pane: protocol::PaneId,
        report: ptysession::Report,
    },
    FirstRun(oobe::Event),
    Document(crate::panes::editor::document_request::DocumentRequest),
    Link {
        pane: protocol::PaneId,
        url: String,
        choice: link_choice::LinkChoice,
    },
}
