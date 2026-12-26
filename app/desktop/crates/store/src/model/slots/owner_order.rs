use crate::slots::marking::decoration::Decoration;

#[derive(Debug, Default, Clone)]
pub(crate) struct OwnerOrder(Vec<String>);

impl OwnerOrder {
    pub(crate) fn of<'a>(owners: impl IntoIterator<Item = &'a str>) -> Self {
        Self(owners.into_iter().map(str::to_owned).collect())
    }

    pub(crate) fn place<'a>(
        &self,
        owner: &'a str,
    ) -> (usize, &'a str) {
        let held = self.0.iter().position(|known| known == owner);
        (held.unwrap_or(usize::MAX), owner)
    }

    pub(crate) fn arranged(
        &self,
        mut decorations: Vec<Decoration>,
    ) -> Vec<Decoration> {
        decorations.sort_by(|left, right| self.place(&left.owner).cmp(&self.place(&right.owner)));
        decorations
    }
}

#[cfg(test)]
mod tests {
    use serde_json::Value;

    use super::*;
    use crate::slots::marking::decoration_kind::DecorationKind;

    fn marked((owner, text): &(&str, u8)) -> Decoration {
        Decoration {
            owner: (*owner).to_owned(),
            kind: DecorationKind::Badge,
            data: Value::from(*text),
        }
    }

    #[test]
    fn owners_come_in_the_given_order_and_strangers_last_by_id() {
        let given = [
            ("aa", 1),
            ("yy", 2),
            ("git", 3),
            ("bb", 4),
            ("zz", 5),
            ("git", 6),
        ];
        let order = OwnerOrder::of(["git", "zz", "aa"]);
        let arranged = order.arranged(given.iter().map(marked).collect());
        let seen: Vec<(&str, &Value)> = arranged
            .iter()
            .map(|decoration| (decoration.owner.as_str(), &decoration.data))
            .collect();
        let expected = [
            ("git", 3),
            ("git", 6),
            ("zz", 5),
            ("aa", 1),
            ("bb", 4),
            ("yy", 2),
        ];
        let expected = expected.map(|(owner, text)| (owner, Value::from(text)));
        assert_eq!(
            seen,
            expected
                .iter()
                .map(|(owner, text)| (*owner, text))
                .collect::<Vec<_>>()
        );
    }
}
