use crate::page::body::Body;
use crate::page::header::Header;

#[derive(Debug, Clone, Default)]
pub struct Filling {
    pub header: Option<Header>,
    pub body: Body,
}
