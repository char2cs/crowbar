#[derive(Debug, Clone, PartialEq)]
pub struct EmptyNotice {
    icon: String,
    title: String,
}

impl EmptyNotice {
    pub(crate) fn new(
        icon: impl Into<String>,
        title: impl Into<String>,
    ) -> Self {
        Self {
            icon: icon.into(),
            title: title.into(),
        }
    }

    pub fn icon(&self) -> &str {
        &self.icon
    }

    pub fn title(&self) -> &str {
        &self.title
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_keeps_its_icon_and_title() {
        let notice = EmptyNotice::new("books", "Nothing yet");
        assert_eq!((notice.icon(), notice.title()), ("books", "Nothing yet"));
    }
}
