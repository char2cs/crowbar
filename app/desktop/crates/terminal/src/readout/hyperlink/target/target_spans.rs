use std::ops::Range;

use crate::readout::hyperlink::scan::PathMatch;
use crate::readout::hyperlink::scan::address_runs;
use crate::readout::hyperlink::scan::find_paths;
use crate::readout::hyperlink::scan::find_urls;
use crate::readout::hyperlink::target::link_target::LinkTarget;
use crate::readout::hyperlink::target::target_span::TargetSpan;

pub(crate) fn target_spans(text: &str) -> Vec<TargetSpan> {
    let runs = address_runs(text);
    let urls = find_urls(text)
        .into_iter()
        .filter_map(|span| url_span(text, span));
    let files = find_paths(text)
        .into_iter()
        .filter_map(|found| file_span(text, &found, &runs));
    urls.chain(files).collect()
}

fn url_span(
    text: &str,
    span: Range<usize>,
) -> Option<TargetSpan> {
    let address = text.get(span.clone())?.to_owned();
    Some(TargetSpan {
        target: LinkTarget::Url(address),
        start: span.start,
        end: span.end,
    })
}

fn file_span(
    text: &str,
    found: &PathMatch,
    runs: &[Range<usize>],
) -> Option<TargetSpan> {
    let inside_address = runs.iter().any(|run| run.contains(&found.span.start));
    if inside_address {
        return None;
    }
    let path = text.get(found.span.start..found.path_end)?.to_owned();
    let target = LinkTarget::File {
        path,
        line: found.line,
    };
    Some(TargetSpan {
        target,
        start: found.span.start,
        end: found.span.end,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn urls_and_files_are_both_found_and_addresses_hide_their_paths() {
        let spans = target_spans("see https://x.dev/a/b and src/lib.rs:3 or ftp://h/a/b");
        let targets: Vec<LinkTarget> = spans.into_iter().map(|span| span.target).collect();
        assert_eq!(
            targets,
            [
                LinkTarget::Url("https://x.dev/a/b".into()),
                LinkTarget::File {
                    path: "src/lib.rs".into(),
                    line: Some(3)
                },
            ]
        );
    }
}
