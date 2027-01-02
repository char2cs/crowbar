use stage::Page;
use ui::Surface;

pub(crate) fn surface_of(page: Page) -> Surface {
    match page {
        Page::Code => Surface::Window,
        Page::Threads | Page::Thread | Page::Files => Surface::Ground,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_code_stands_on_no_space() {
        let plain = Page::ALL.map(|page| surface_of(page) == Surface::Window);
        let code = Page::ALL.map(|page| page == Page::Code);
        assert_eq!(plain, code);
    }
}
