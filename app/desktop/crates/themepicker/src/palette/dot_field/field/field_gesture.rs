#[derive(Debug, Clone, Copy, PartialEq, Eq, Default)]
pub(crate) enum FieldGesture {
    #[default]
    Idle,
    Pressed,
    Dragging(usize),
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_taken_gesture_leaves_the_field_idle() {
        let mut gesture = FieldGesture::Pressed;
        assert_eq!(std::mem::take(&mut gesture), FieldGesture::Pressed, "taken");
        assert_eq!(gesture, FieldGesture::Idle, "left behind");
    }
}
