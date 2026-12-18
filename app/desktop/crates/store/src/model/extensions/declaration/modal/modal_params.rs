use crate::extensions::declaration::modal::modal_decl::ModalDecl;
use crate::extensions::declaration::modal::modal_params_refused::ModalParamsRefused;
use crate::extensions::invocation::actions::request::action_target::ActionTarget;

type Pair = (String, String);

pub type ModalParams = Vec<Pair>;

const MAX_PAIRS: usize = 8;
const MAX_BYTES: usize = 256;

pub(crate) fn resolve(
    decl: &ModalDecl,
    target: &ActionTarget,
) -> Result<ModalParams, ModalParamsRefused> {
    if decl.params.len() > MAX_PAIRS {
        return Err(ModalParamsRefused::TooMany);
    }
    let named = decl
        .params
        .iter()
        .map(|name| pair(name, target))
        .collect::<Result<Vec<_>, _>>()?;
    Ok(named.into_iter().flatten().collect())
}

fn pair(
    name: &str,
    target: &ActionTarget,
) -> Result<Option<Pair>, ModalParamsRefused> {
    let (key, id) = match name {
        "folder" => ("folderId", &target.folder),
        "thread" => ("threadId", &target.thread),
        "space" => ("spaceId", &target.space),
        other => return Err(ModalParamsRefused::Unknown(other.to_owned())),
    };
    let Some(id) = id else {
        return Ok(None);
    };
    if id.len() > MAX_BYTES {
        return Err(ModalParamsRefused::TooLong);
    }
    Ok(Some((key.to_owned(), id.clone())))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn decl(params: &[&str]) -> ModalDecl {
        ModalDecl {
            id: "discard".into(),
            title: String::new(),
            entry: String::new(),
            size: String::new(),
            params: params.iter().map(|name| (*name).to_owned()).collect(),
        }
    }

    fn target() -> ActionTarget {
        ActionTarget {
            space: Some("p".into()),
            folder: Some("f".into()),
            thread: None,
        }
    }

    #[test]
    fn only_the_declared_ids_the_row_has_are_passed() {
        let cases = [
            (vec![], vec![]),
            (vec!["folder"], vec![("folderId", "f")]),
            (
                vec!["space", "folder", "thread"],
                vec![("spaceId", "p"), ("folderId", "f")],
            ),
        ];
        for (names, expected) in cases {
            let expected: Vec<(String, String)> = expected
                .into_iter()
                .map(|(key, id)| (key.to_owned(), id.to_owned()))
                .collect();
            assert_eq!(resolve(&decl(&names), &target()), Ok(expected), "{names:?}");
        }
    }

    #[test]
    fn a_modal_over_eight_pairs_a_long_id_or_an_unknown_name_is_refused() {
        let nine = vec!["folder"; 9];
        let long = ActionTarget {
            folder: Some("x".repeat(257)),
            ..ActionTarget::default()
        };
        assert_eq!(
            resolve(&decl(&nine), &target()),
            Err(ModalParamsRefused::TooMany)
        );
        assert_eq!(
            resolve(&decl(&["folder"]), &long),
            Err(ModalParamsRefused::TooLong)
        );
        assert_eq!(
            resolve(&decl(&["branch"]), &target()),
            Err(ModalParamsRefused::Unknown("branch".into()))
        );
    }

    #[test]
    fn eight_pairs_of_the_largest_size_are_allowed() {
        let eight = vec!["folder"; 8];
        let largest = ActionTarget {
            folder: Some("x".repeat(256)),
            ..ActionTarget::default()
        };
        assert_eq!(
            resolve(&decl(&eight), &largest).map(|pairs| pairs.len()),
            Ok(8)
        );
    }
}
