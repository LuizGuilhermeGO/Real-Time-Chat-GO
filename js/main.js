let test = document.getElementById("inTest");
let btnTest = document.getElementById("btnTest");
let btnOut = document.getElementById("btnOut");
let outMessage = document.getElementById("outMessage");
const stableConn = new WebSocket("ws://localhost:8080/ws");
//wss://localhost:8080/ws
stableConn.addEventListener("open", () => {
    console.log(`Connect to ${stableConn.url}`);
    // setInterval(() =>{
    //     stableConn.send("ping")
    //     console.log("Sending Ping")
    // }, 100000)
})
// stableConn.onopen = function(){
//     console.log(`Connect to ${stableConn.url}`);
// }

btnTest.addEventListener("click", () =>{
    console.log(test.value);
    stableConn.send(test.value)
})

btnOut.addEventListener("click", () =>{    
    stableConn.close();
    console.log("Desconectado");
})
stableConn.onmessage = function(event){
    let li = document.createElement("li")
    li.textContent = event.data
    console.log(event.data)
    outMessage.appendChild(li)
    //outMessage.innerHTML = event.data   
}
// stableConn.addEventListener("close", () => {
//     stableConn.send("Cliente Desconectou")
// })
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