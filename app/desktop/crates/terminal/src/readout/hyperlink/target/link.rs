use crate::readout::hyperlink::target::link_target::LinkTarget;
use crate::readout::snapshot::Highlight;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Link {
    pub target: LinkTarget,
    pub cells: Vec<Highlight>,
}
