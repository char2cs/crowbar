use gpui::SharedString;
use stage::Page;

pub(crate) fn part(
    name: &str,
    page: Page,
) -> SharedString {
    let page = match page {
        Page::Threads => "threads",
        Page::Thread => "thread",
        Page::Code => "code",
        Page::Files => "files",
    };
    format!("{name}-{page}").into()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_page_names_its_parts_apart() {
        let names = Page::ALL.map(|page| part("back", page).to_string());
        assert_eq!(
            names,
            ["back-threads", "back-thread", "back-code", "back-files"]
        );
    }
}
