use crate::store::pair::pairing::offer::Offer;

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum OfferState {
    Minting,
    Failed,
    Ready(Offer),
    Lapsed,
}
