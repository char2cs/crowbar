use serde::{Deserialize, Serialize};

use crate::request::glass::link::Link;
use crate::shape::frame::Frame;

#[derive(Debug, Clone, PartialEq, Serialize, Deserialize)]
pub struct Capsule {
    pub link: Link,
    pub frame: Frame,
    pub clip: Frame,
    pub word: String,
    pub name: String,
    pub label: String,
}
