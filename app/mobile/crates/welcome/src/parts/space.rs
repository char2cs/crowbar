use gradient::SpaceTheme;

use crate::parts::threads::Threads;

#[derive(Debug, Clone, PartialEq)]
pub struct Space {
    pub id: String,
    pub name: String,
    pub theme: SpaceTheme,
    pub threads: Threads,
}
