use std::collections::HashSet;

#[derive(Debug, Default)]
pub struct FamilyNames {
    held: HashSet<&'static str>,
    drawable: Option<Vec<&'static str>>,
}

impl FamilyNames {
    #[must_use]
    pub fn among(drawable: &[&'static str]) -> Self {
        Self {
            drawable: Some(drawable.to_vec()),
            ..Self::default()
        }
    }

    pub(crate) fn intern(
        &mut self,
        name: &str,
        own: &'static str,
    ) -> Option<&'static str> {
        if name.is_empty() {
            return None;
        }
        let drawable = self.drawable.as_ref();
        if drawable.is_some_and(|drawable| !drawable.contains(&name)) {
            return Some(own);
        }
        if let Some(known) = self.held.get(name) {
            return Some(known);
        }
        let kept: &'static str = Box::leak(name.to_owned().into_boxed_str());
        self.held.insert(kept);
        Some(kept)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_name_is_kept_once_and_an_empty_one_is_no_choice() {
        let mut names = FamilyNames::default();
        let first = names.intern("Inter", "Ours").unwrap();
        let again = names.intern(&String::from("Inter"), "Ours").unwrap();
        assert!(std::ptr::eq(first, again));
        assert_eq!(first, "Inter");
        assert_eq!(names.intern("", "Ours"), None);
    }

    #[test]
    fn only_a_family_that_can_be_drawn_is_let_in() {
        let mut names = FamilyNames::among(&["Inter", "Ours"]);
        for (name, worn) in [
            ("Inter", Some("Inter")),
            ("Helvetica", Some("Ours")),
            ("inter", Some("Ours")),
            ("", None),
        ] {
            assert_eq!(names.intern(name, "Ours"), worn, "{name:?}");
        }
    }
}
