use crate::readout::hyperlink::target::link_target::LinkTarget;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) struct TargetSpan {
    pub(crate) target: LinkTarget,
    pub(crate) start: usize,
    pub(crate) end: usize,
}
