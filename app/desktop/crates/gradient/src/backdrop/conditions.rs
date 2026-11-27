use crate::backdrop::{Backing, Scheme};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Conditions {
    scheme: Scheme,
    backing: Backing,
}

impl Conditions {
    pub const fn new(
        scheme: Scheme,
        backing: Backing,
    ) -> Self {
        Self { scheme, backing }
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
    }
}
