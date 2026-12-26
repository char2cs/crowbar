use crate::panes::surface::content::source::ide_menu::ide_menu_action::IdeMenuAction;
use crate::panes::surface::editor::document::document_request::DocumentRequest;
use crate::panes::surface::terminals::link::link_choice;
use crate::shell::dialogs::prompt::unsaved::queue::close_choice::CloseChoice;
use crate::shell::shell_state::seat::Seat;
#[derive(Debug, Clone, PartialEq)]
pub(crate) enum ShellRequest {
    Sidebar(Seat, sidebar::Command),
    Startup(startup::Command),
    ResumeClosing,
    NameNextUntitled,
    SaveAbandoned(protocol::PaneId),
    SelectProject(u8),
    Closing(CloseChoice),
    ReloadDiscarding(protocol::PaneId),
    DataChanged,
    SettingsWebviewMoved,
    Outcome(store::Outcome),
    Command(Seat, keymap::ShellCommand),
    Contextual(Seat, keymap::ContextualCommand),
    KeymapChanged,
    PaneSettingsChanged,
    AppearanceChanged,
    ExtensionSettings(String),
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
    Document(DocumentRequest),
    Link {
        pane: protocol::PaneId,
        url: String,
        choice: link_choice::LinkChoice,
    },
}
