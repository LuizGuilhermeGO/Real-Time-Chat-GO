var test = document.getElementById("inTest");
var btnTest = document.getElementById("btnTest");
var outMessage = document.getElementById("outMessage");
const stableConn = new WebSocket("ws://localhost:8080/ws");

stableConn.addEventListener("open", () => {
    console.log(`Connect to ${stableConn.url}`);
})
// stableConn.onopen = function(){
//     console.log(`Connect to ${stableConn.url}`);
// }
btnTest.addEventListener("click", () =>{
    //console.log(test.value);
    stableConn.send(test.value)
})
stableConn.onmessage = function(event){
    let li = document.createElement("li")
    li.textContent = event.data
    console.log(event.data)
    outMessage.appendChild(li)
    //outMessage.innerHTML = event.data   
}
stableConn.addEventListener("close", () => {
    stableConn.send("Cliente Desconectou")
})
// stableConn.onclose = function(){
//     console.log("WebSocket connection closed, retrying...");
//     setTimeout(stableConn, 1000);
//  }
//    stableConn.close()
        // stableConn.onopen()
        // stableConn.send(asd)
        // stableConn.onmessage((e) =>{
        //     console.log(e.data);
        // })