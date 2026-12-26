use gpui::{Bounds, Pixels};
use sidebar::{ExtensionPanel, PanelContext};

#[derive(Debug, Clone, PartialEq)]
pub struct PanelHole {
    pub panel: ExtensionPanel,
    pub entry: String,
    pub context: PanelContext,
    pub bounds: Bounds<Pixels>,
}
