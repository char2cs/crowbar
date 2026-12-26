use crate::paint::backdrop::{Backing, Scheme, SidebarSide};

const NOMINAL_SIDEBAR: f32 = 260.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Conditions {
    scheme: Scheme,
    backing: Backing,
    sidebar: SidebarSide,
    sidebar_width: f32,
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
            sidebar_width: NOMINAL_SIDEBAR,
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

    #[must_use]
    pub const fn with_sidebar_width(
        mut self,
        width: f32,
    ) -> Self {
        self.sidebar_width = width;
        self
    }

    pub fn sidebar(self) -> SidebarSide {
        self.sidebar
    }

    pub fn sidebar_width(self) -> f32 {
        self.sidebar_width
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
        assert!((conditions.sidebar_width() - NOMINAL_SIDEBAR).abs() < f32::EPSILON);
        let wide = moved.with_sidebar_width(640.0);
        assert!(
            (wide.sidebar_width() - 640.0).abs() < f32::EPSILON,
            "{wide:?}"
        );
    }
}
