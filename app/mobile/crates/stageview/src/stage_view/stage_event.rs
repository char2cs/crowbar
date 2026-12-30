use sidebar::HostId;
use stage::Page;

use crate::rail::rail_button::RailButton;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum StageEvent {
    Moved,
    Title(Page),
    Button(Page, &'static str),
    Host(HostId),
    Rail(RailButton),
}
