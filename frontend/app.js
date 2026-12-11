const input = document.querySelector(".text");
const cta = document.querySelector(".btn");
const content = document.querySelector(".content");
const close = document.querySelector("i");
const bg = document.querySelector(".result");


let text = ''
bg.style.display = "none"

async function sanitize() {
    if (!input.value) {
        alert("No text");
        return
    }
    
    try{
        const res = await fetch(`http://localhost:8080/sanitize/${input.value}`, {method: "GET"});
        const result =  await res.json()
        text = result?.content;
        content.innerHTML = text
         bg.style.display = "block"

    }catch(e){
        console.log(e)
        alert(e,"Something went wrong");
    }


}

cta.addEventListener("click",  ()=>sanitize())

close.addEventListener("click",  ()=>{
    bg.style.display = "none";
    input.value= "";
})
