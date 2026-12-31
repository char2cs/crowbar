use gradient::TextureKind;

pub(super) const fn named(kind: TextureKind) -> &'static str {
    match kind {
        TextureKind::None => "None",
        TextureKind::Grain => "Grain",
        TextureKind::Sand => "Sand",
        TextureKind::Denim => "Denim",
        TextureKind::Tweed => "Tweed",
    }
}

pub(super) fn texture_named(name: &str) -> Option<TextureKind> {
    TextureKind::ALL
        .into_iter()
        .find(|kind| named(*kind) == name)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_texture_is_found_by_its_name() {
        for kind in TextureKind::ALL {
            assert_eq!(texture_named(named(kind)), Some(kind));
        }
        assert_eq!(texture_named("Felt"), None);
    }
}
