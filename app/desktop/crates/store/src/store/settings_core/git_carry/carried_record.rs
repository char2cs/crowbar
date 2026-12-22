use std::collections::{BTreeMap, BTreeSet};

use settings::Value;

const CARRIED: &str = "gitSettingsCarriedHosts";
const OLD_KEYS: [&str; 2] = ["compactGitStatusBadges", "showGitStatusInFileTree"];

pub(super) fn old_settings(values: &BTreeMap<String, Value>) -> Vec<(&'static str, Value)> {
    let held = OLD_KEYS
        .into_iter()
        .filter_map(|key| values.get(key).map(|value| (key, value.clone())));
    held.collect()
}

pub(super) fn carried_in(values: &BTreeMap<String, Value>) -> Vec<String> {
    match values.get(CARRIED) {
        Some(Value::List(hosts)) => hosts.clone(),
        _ => Vec::new(),
    }
}

pub(super) fn add_carried(
    values: &mut BTreeMap<String, Value>,
    host: &str,
) {
    if old_settings(values).is_empty() {
        return;
    }
    let mut hosts = carried_in(values);
    hosts.push(host.to_owned());
    values.insert(CARRIED.to_owned(), Value::List(hosts));
}

pub(super) fn forget_once_carried(
    values: &mut BTreeMap<String, Value>,
    listed: &BTreeSet<String>,
) {
    let carried = carried_in(values);
    let all = !listed.is_empty() && listed.iter().all(|host| carried.contains(host));
    if !all {
        return;
    }
    values.retain(|key, _| key != CARRIED && !OLD_KEYS.contains(&key.as_str()));
}

#[cfg(test)]
mod tests {
    use super::*;

    fn held(keys: &[&str]) -> BTreeMap<String, Value> {
        keys.iter()
            .map(|key| ((*key).to_owned(), Value::Bool(true)))
            .collect()
    }

    fn after_recording(
        keys: &[&str],
        (host, listed): (&str, &[&str]),
    ) -> Vec<String> {
        let mut values = held(keys);
        add_carried(&mut values, host);
        let listed = listed.iter().map(|host| (*host).to_owned()).collect();
        forget_once_carried(&mut values, &listed);
        values.into_keys().collect()
    }

    type Case = (
        &'static [&'static str],
        &'static [&'static str],
        &'static [&'static str],
    );

    const CASES: [Case; 4] = [
        (
            &["compactGitStatusBadges", "themeMode"],
            &["a"],
            &["themeMode"],
        ),
        (
            &["showGitStatusInFileTree"],
            &["a", "b"],
            &["gitSettingsCarriedHosts", "showGitStatusInFileTree"],
        ),
        (&["themeMode"], &["a", "b"], &["themeMode"]),
        (
            &["compactGitStatusBadges"],
            &[],
            &["compactGitStatusBadges", "gitSettingsCarriedHosts"],
        ),
    ];

    #[test]
    fn the_old_keys_and_the_list_go_only_once_every_listed_host_is_recorded() {
        for (keys, listed, left) in CASES {
            assert_eq!(after_recording(keys, ("a", listed)), left, "{keys:?}");
        }
    }
}
