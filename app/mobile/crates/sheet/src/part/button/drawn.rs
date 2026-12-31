pub trait Drawn: Copy + Into<String> + Into<&'static [u8]> {}

impl<Icon: Copy + Into<String> + Into<&'static [u8]>> Drawn for Icon {}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::Drawing;

    fn name_of(icon: impl Drawn) -> String {
        icon.into()
    }

    #[test]
    fn what_has_a_name_and_a_drawing_can_be_shown() {
        assert_eq!(name_of(Drawing("Plus")), "Plus");
    }
}
