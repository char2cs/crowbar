mod need;
mod touch_place;

pub(crate) use need::Need;
pub(crate) use touch_place::TouchPlace;

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub enum Client {
    #[default]
    Desktop,
    Touch {
        shortcuts: Vec<String>,
    },
}

impl Client {
    pub(crate) fn has(
        &self,
        need: Need,
    ) -> bool {
        match self {
            Self::Desktop => true,
            Self::Touch { shortcuts } => need == Need::Keyboard && !shortcuts.is_empty(),
        }
    }

    pub(crate) fn meets(
        &self,
        need: Option<Need>,
    ) -> bool {
        need.is_none_or(|need| self.has(need))
    }

    pub(crate) fn carries_out(
        &self,
        command: &str,
    ) -> bool {
        match self {
            Self::Desktop => true,
            Self::Touch { shortcuts } => shortcuts.iter().any(|known| known == command),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_desktop_has_everything_and_a_phone_has_keys_once_they_are_plugged_in() {
        let touch = |shortcuts: &[&str]| Client::Touch {
            shortcuts: shortcuts.iter().map(|&id| id.to_owned()).collect(),
        };
        let cases = [
            (Client::Desktop, [true, true, true, true], true),
            (touch(&[]), [false, false, false, false], false),
            (touch(&["tabs.new"]), [false, true, false, false], true),
        ];
        for (client, wanted, carried) in cases {
            let needs = [Need::Window, Need::Keyboard, Need::Files, Need::DenseRows];
            assert_eq!(needs.map(|need| client.has(need)), wanted, "{client:?}");
            assert_eq!(client.carries_out("tabs.new"), carried, "{client:?}");
            assert!(client.meets(None), "{client:?}");
        }
    }
}
