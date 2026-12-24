use std::rc::Rc;

use sidebar::{ProjectId, TreeShape};

use crate::panels::Listed;

#[derive(Debug)]
pub(super) struct TailKey {
    pub(super) spaces: Listed,
    pub(super) active: Option<ProjectId>,
    pub(super) shape: TreeShape,
    pub(super) ui_scale: f32,
}

impl PartialEq for TailKey {
    fn eq(
        &self,
        other: &Self,
    ) -> bool {
        let same = Rc::ptr_eq(&self.spaces, &other.spaces);
        same && self.active == other.active
            && self.shape == other.shape
            && self.ui_scale.to_bits() == other.ui_scale.to_bits()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use sidebar::Tree;

    #[test]
    fn only_the_same_listing_active_space_and_shape_match() {
        let spaces: Listed = Vec::new().into();
        let mut tree = Tree::default();
        let first = tree.shape();
        tree.cancel_removal();
        let key = |spaces: &Listed, active: Option<&str>, shape| TailKey {
            spaces: Rc::clone(spaces),
            active: active.map(ProjectId::from),
            shape,
            ui_scale: 1.0,
        };
        let held = key(&spaces, None, first);
        assert_eq!(held, key(&spaces, None, first));
        let other: Listed = Vec::new().into();
        assert_ne!(held, key(&other, None, first), "a new listing");
        assert_ne!(held, key(&spaces, Some("inv"), first), "another space");
        assert_ne!(held, key(&spaces, None, tree.shape()), "another shape");
    }
}
