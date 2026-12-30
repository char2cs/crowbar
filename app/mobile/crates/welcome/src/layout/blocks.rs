use crate::layout::block::Block;
use crate::layout::span::Span;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct Blocks {
    pub(crate) welcome: Block,
    pub(crate) heading: Block,
    pub(crate) field: Block,
    pub(crate) address_note: Block,
    pub(crate) code_note: Block,
    pub(crate) print_note: Block,
    pub(crate) fingerprint: Block,
    pub(crate) under_camera: Block,
    pub(crate) arrival: Block,
    pub(crate) places: Block,
    pub(crate) typing_foot: Block,
    pub(crate) print_foot: Block,
    pub(crate) scan_foot: Block,
    pub(crate) spaces_foot: Block,
}

pub(crate) const BLOCKS: [Blocks; 3] = [
    Blocks {
        welcome: Block {
            left: Span(0.0, 28.0),
            top: Span(0.25, -6.5),
            width: Span(1.0, -56.0),
        },
        heading: Block {
            left: Span(0.0, 28.0),
            top: Span(0.0, 122.0),
            width: Span(1.0, -56.0),
        },
        field: Block {
            left: Span(0.0, 28.0),
            top: Span(0.0, 182.0),
            width: Span(1.0, -56.0),
        },
        address_note: Block {
            left: Span(0.0, 28.0),
            top: Span(0.0, 256.0),
            width: Span(1.0, -56.0),
        },
        code_note: Block {
            left: Span(0.0, 28.0),
            top: Span(0.0, 262.0),
            width: Span(1.0, -56.0),
        },
        print_note: Block {
            left: Span(0.0, 28.0),
            top: Span(0.0, 174.0),
            width: Span(1.0, -56.0),
        },
        fingerprint: Block {
            left: Span(0.0, 28.0),
            top: Span(0.0, 248.0),
            width: Span(1.0, -56.0),
        },
        under_camera: Block {
            left: Span(0.0, 28.0),
            top: Span(1.0, -326.0),
            width: Span(1.0, -56.0),
        },
        arrival: Block {
            left: Span(0.0, 28.0),
            top: Span(0.25, -24.5),
            width: Span(1.0, -56.0),
        },
        places: Block {
            left: Span(0.0, 28.0),
            top: Span(0.6, -140.4),
            width: Span(1.0, -28.0),
        },
        typing_foot: Block {
            left: Span(0.0, 28.0),
            top: Span(1.0, -104.0),
            width: Span(1.0, -56.0),
        },
        print_foot: Block {
            left: Span(0.0, 28.0),
            top: Span(1.0, -168.0),
            width: Span(1.0, -56.0),
        },
        scan_foot: Block {
            left: Span(0.0, 28.0),
            top: Span(1.0, -168.0),
            width: Span(1.0, -56.0),
        },
        spaces_foot: Block {
            left: Span(0.0, 28.0),
            top: Span(1.0, -104.0),
            width: Span(1.0, -56.0),
        },
    },
    Blocks {
        welcome: Block {
            left: Span(0.0, 96.0),
            top: Span(0.5, -258.0),
            width: Span(1.0, -192.0),
        },
        heading: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -222.0),
            width: Span(0.0, 404.0),
        },
        field: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -148.0),
            width: Span(0.0, 404.0),
        },
        address_note: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -74.0),
            width: Span(0.0, 404.0),
        },
        code_note: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -68.0),
            width: Span(0.0, 404.0),
        },
        print_note: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -156.0),
            width: Span(0.0, 404.0),
        },
        fingerprint: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -82.0),
            width: Span(0.0, 404.0),
        },
        under_camera: Block {
            left: Span(0.0, 96.0),
            top: Span(0.5, -104.0),
            width: Span(0.0, 390.0),
        },
        arrival: Block {
            left: Span(0.0, 96.0),
            top: Span(0.5, -152.0),
            width: Span(1.0, -192.0),
        },
        places: Block {
            left: Span(0.0, 96.0),
            top: Span(0.5, -34.0),
            width: Span(1.0, -96.0),
        },
        typing_foot: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, 74.0),
            width: Span(0.0, 346.0),
        },
        print_foot: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, 110.0),
            width: Span(0.0, 346.0),
        },
        scan_foot: Block {
            left: Span(0.0, 96.0),
            top: Span(0.5, 116.0),
            width: Span(0.0, 300.0),
        },
        spaces_foot: Block {
            left: Span(0.0, 96.0),
            top: Span(0.5, 236.0),
            width: Span(0.0, 300.0),
        },
    },
    Blocks {
        welcome: Block {
            left: Span(0.0, 72.0),
            top: Span(0.5, -274.0),
            width: Span(1.0, -144.0),
        },
        heading: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -222.0),
            width: Span(0.0, 404.0),
        },
        field: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -148.0),
            width: Span(0.0, 404.0),
        },
        address_note: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -74.0),
            width: Span(0.0, 404.0),
        },
        code_note: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -68.0),
            width: Span(0.0, 404.0),
        },
        print_note: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -156.0),
            width: Span(0.0, 404.0),
        },
        fingerprint: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, -82.0),
            width: Span(0.0, 404.0),
        },
        under_camera: Block {
            left: Span(0.0, 72.0),
            top: Span(0.56, 140.0),
            width: Span(0.0, 520.0),
        },
        arrival: Block {
            left: Span(0.0, 72.0),
            top: Span(0.5, -152.0),
            width: Span(1.0, -144.0),
        },
        places: Block {
            left: Span(0.0, 72.0),
            top: Span(0.5, -34.0),
            width: Span(1.0, -72.0),
        },
        typing_foot: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, 74.0),
            width: Span(0.0, 346.0),
        },
        print_foot: Block {
            left: Span(0.5, -202.0),
            top: Span(0.5, 110.0),
            width: Span(0.0, 346.0),
        },
        scan_foot: Block {
            left: Span(0.0, 72.0),
            top: Span(0.56, 330.0),
            width: Span(0.0, 300.0),
        },
        spaces_foot: Block {
            left: Span(0.0, 72.0),
            top: Span(0.5, 236.0),
            width: Span(0.0, 300.0),
        },
    },
];
