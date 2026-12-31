pub(crate) fn id_words(id: &str) -> String {
    let words = id.split(['-', '_']).filter(|word| !word.is_empty());
    words.map(capitalised).collect::<Vec<_>>().join(" ")
}

fn capitalised(word: &str) -> String {
    let mut letters = word.chars();
    let first = letters.next().into_iter().flat_map(char::to_uppercase);
    first.chain(letters).collect()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_id_reads_as_words() {
        for (id, words) in [
            ("agent", "Agent"),
            ("my-agent", "My Agent"),
            ("build__bot2-", "Build Bot2"),
            ("inHouse", "InHouse"),
            ("", ""),
        ] {
            assert_eq!(id_words(id), words);
        }
    }
}
