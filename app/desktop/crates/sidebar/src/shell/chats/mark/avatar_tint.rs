const ROSE: u32 = 0x00be_123c;
const AMBER: u32 = 0x00b4_5309;
const EMERALD: u32 = 0x0004_785f;
const CYAN: u32 = 0x000e_7490;
const INDIGO: u32 = 0x0043_38ca;
const VIOLET: u32 = 0x006d_28d9;
const SLATE: u32 = 0x0031_4158;
const PINK: u32 = 0x00be_185d;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub enum AvatarTint {
    Rose,
    Amber,
    Emerald,
    Cyan,
    #[default]
    Indigo,
    Violet,
    Slate,
    Pink,
}

impl AvatarTint {
    /// The tint's `0x00RRGGBB` fill, behind a letter tile.
    #[must_use]
    pub fn rgb(self) -> u32 {
        match self {
            Self::Rose => ROSE,
            Self::Amber => AMBER,
            Self::Emerald => EMERALD,
            Self::Cyan => CYAN,
            Self::Indigo => INDIGO,
            Self::Violet => VIOLET,
            Self::Slate => SLATE,
            Self::Pink => PINK,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const ALL: [AvatarTint; 8] = [
        AvatarTint::Rose,
        AvatarTint::Amber,
        AvatarTint::Emerald,
        AvatarTint::Cyan,
        AvatarTint::Indigo,
        AvatarTint::Violet,
        AvatarTint::Slate,
        AvatarTint::Pink,
    ];

    #[test]
    fn every_tint_is_distinct() {
        let fills: std::collections::BTreeSet<u32> = ALL.iter().map(|tint| tint.rgb()).collect();
        assert_eq!(fills.len(), ALL.len(), "{fills:?}");
    }
}
