use sidebar::HostId;

use crate::page::spot::Spot;
use crate::rail::rail_button::RailButton;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum StageEvent {
    Moved,
    Title(Spot),
    Button(Spot, &'static str),
    Host(HostId),
    Rail(RailButton),
}
