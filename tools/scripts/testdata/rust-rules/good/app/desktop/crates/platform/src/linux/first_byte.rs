#[allow(
    unsafe_code,
    reason = "reading through a raw pointer is the FFI boundary of this fixture"
)]
pub unsafe fn first_byte(ptr: *const u8) -> u8 {
    unsafe { *ptr }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reads_the_byte() {
        let byte = 7_u8;
        assert_eq!(unsafe { first_byte(&raw const byte) }, 7);
    }
}
