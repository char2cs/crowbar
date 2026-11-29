use crate::backdrop::{Backing, Scheme, SidebarSide};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Conditions {
    scheme: Scheme,
    backing: Backing,
    sidebar: SidebarSide,
}

impl Conditions {
    pub const fn new(
        scheme: Scheme,
        backing: Backing,
    ) -> Self {
        Self {
            scheme,
            backing,
            sidebar: SidebarSide::Left,
        }
    }

    #[must_use]
    pub const fn with_sidebar(
        mut self,
        side: SidebarSide,
    ) -> Self {
        self.sidebar = side;
        self
    }

    pub fn sidebar(self) -> SidebarSide {
        self.sidebar
    }

    pub fn scheme(self) -> Scheme {
        self.scheme
    }

    pub fn backing(self) -> Backing {
        self.backing
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_the_scheme_and_the_backing() {
        let conditions = Conditions::new(Scheme::Dark, Backing::Opaque);
        let kept = (conditions.scheme(), conditions.backing());
        assert_eq!(kept, (Scheme::Dark, Backing::Opaque), "{conditions:?}");
        assert_eq!(conditions.sidebar(), SidebarSide::Left, "until told");
        let moved = conditions.with_sidebar(SidebarSide::Right);
        assert_eq!(moved.sidebar(), SidebarSide::Right, "{moved:?}");
    }
}
