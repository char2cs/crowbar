mod extension_panels;
mod pane_focus;
mod scope;
mod space;
mod swipe;

pub use extension_panels::ExtensionPanels;
pub use extension_panels::panel_context::PanelContext;
pub use extension_panels::panel_entry::PanelEntry;
pub use pane_focus::PaneFocus;
pub use pane_focus::current_chat::CurrentChat;
pub use pane_focus::focus::Focus;
pub use pane_focus::running_agent::RunningAgent;
pub use scope::IconTarget;
pub use scope::Project;
pub use scope::ProjectId;
pub use scope::Requests;
pub use space::ActiveSpace;
pub use space::HostSpaces;
pub use space::ScopeSync;
pub use space::SpaceFacts;
pub use space::SpaceIcon;
pub use space::SpaceList;
pub use swipe::{
    OverviewGesture, OverviewStance, OverviewStep, SlideDirection, SpaceSwipe, SwipeSample,
    SwipeStep,
};
