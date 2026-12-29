use std::io::{self, Read as _, Write as _};
use std::net::{TcpListener, TcpStream};

const SITE: &str = "<title>site</title>\
<input id=first autofocus><input id=second type=password>\
<a href='#there'>go</a>\
<button onclick='window.focus();second.select()'>ask</button>\
<input type=file>\
<select><option>a<option>b</select>\
<input list=known><datalist id=known><option>x</datalist>\
<button onclick='choose()'>unseen</button>\
<button onclick='setTimeout(() => (choose(), late.append(\"late\")))'>later</button>\
<button onclick='print()'>print</button><p id=late></p>\
<script>first.onfocus = () => { document.title = \"focused\" };\
 onload = () => first.focus();\
 function choose() {\
 Object.assign(document.createElement(\"input\"), {type: \"file\"}).click() }</script>";
const REQUEST_ROOM: usize = 4096;

fn answer(mut request: TcpStream) -> io::Result<()> {
    let mut asked = [0; REQUEST_ROOM];
    let _: usize = request.read(&mut asked)?;
    let length = SITE.len();
    write!(
        request,
        "HTTP/1.1 200 OK\r\ncontent-type: text/html\r\ncontent-length: {length}\r\nconnection: close\r\n\r\n{SITE}"
    )
}

pub(crate) fn site() -> io::Result<String> {
    let listener = TcpListener::bind(("127.0.0.1", 0))?;
    let address = listener.local_addr()?;
    std::thread::spawn(move || {
        let served = listener.incoming().map(|request| request.and_then(answer));
        served.filter(Result::is_err).count()
    });
    Ok(format!("http://{address}/"))
}
