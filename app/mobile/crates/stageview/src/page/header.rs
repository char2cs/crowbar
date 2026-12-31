pub(crate) mod title;
pub(crate) mod words;

use sheet::Face;

use crate::page::header::title::Title;

#[derive(Debug, Clone)]
pub struct Header {
    pub title: Title,
    pub button: Option<Face>,
}
