#[derive(Debug, Clone, PartialEq, Eq)]
pub struct PagePixels {
    pub width: u32,
    pub height: u32,
    pub premultiplied_bgra: Vec<u8>,
}
