<!DOCTYPE html>
<html lang="fr">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Atlas Signature Conciergerie</title>

<link href="https://fonts.googleapis.com/css2?family=Playfair+Display:wght@500&family=Inter:wght@300;400&display=swap" rel="stylesheet">

<style>

body {
    margin: 0;
    font-family: 'Inter', sans-serif;
    background: #0d0d0d;
    color: #eaeaea;
}

h1, h2, h3 {
    font-family: 'Playfair Display', serif;
}

header {
    position: fixed;
    width: 100%;
    padding: 20px 50px;
    display: flex;
    justify-content: space-between;
    background: rgba(0,0,0,0.6);
}

nav a {
    color: white;
    margin-left: 20px;
    text-decoration: none;
}

.lang-btn {
    margin-left: 10px;
    cursor: pointer;
    color: #d4af37;
}

.hero {
    height: 100vh;
    background: url('https://images.unsplash.com/photo-1600585154340-be6161a56a0c') center/cover no-repeat;
    display: flex;
    align-items: center;
    padding: 0 10%;
}

.btn {
    padding: 12px 25px;
    border: 1px solid #d4af37;
    color: #d4af37;
    text-decoration: none;
    margin-right: 10px;
}

.section {
    padding: 100px 10%;
    text-align: center;
}

.services {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px,1fr));
    gap: 30px;
}

.card {
    border: 1px solid #222;
    padding: 30px;
}

form input, form textarea {
    width: 300px;
    padding: 12px;
    background: transparent;
    border: 1px solid #333;
    color: white;
}

footer {
    padding: 40px;
    text-align: center;
}

</style>
</head>

<body>

<header>
    <div>Atlas Signature</div>
    <div>
        <span class="lang-btn" onclick="setLang('fr')">FR</span>
        <span class="lang-btn" onclick="setLang('en')">EN</span>
    </div>
</header>

<section class="hero">
    <div>
        <h1 id="hero-title">L’excellence à Marrakech</h1>
        <p id="hero-sub">Conciergerie haut de gamme pour propriétés d’exception</p>
        <a href="#" class="btn" id="btn1">Estimation privée</a>
        <a href="#" class="btn" id="btn2">Découvrir</a>
    </div>
</section>

<section class="section">
    <h2 id="about-title">Une vision du luxe moderne</h2>
    <p id="about-text">Nous transformons chaque propriété en expérience unique.</p>
</section>

<section class="section">
    <h2 id="services-title">Nos services</h2>
    <div class="services">
        <div class="card" id="s1">Stratégie premium</div>
        <div class="card" id="s2">Expérience voyageurs</div>
        <div class="card" id="s3">Entretien hôtelier</div>
        <div class="card" id="s4">Gestion complète</div>
    </div>
</section>

<section class="section">
    <h2 id="contact-title">Entrer en relation</h2>
    <p id="contact-sub">Estimation sous 24h</p>

    <form onsubmit="sendToWhatsApp(); return false;">
        <input type="text" id="name" placeholder="Nom"><br><br>
        <input type="text" id="phone" placeholder="Téléphone"><br><br>
        <textarea id="message" placeholder="Votre projet"></textarea><br><br>
        <button class="btn" id="submit">Envoyer</button>
    </form>
</section>

<footer id="footer">
    Atlas Signature Conciergerie — Marrakech
</footer>

<script>

let lang = "fr";

function setLang(l) {
    lang = l;

    if(l === "fr") {
        document.getElementById("hero-title").innerText = "L’excellence à Marrakech";
        document.getElementById("hero-sub").innerText = "Conciergerie haut de gamme pour propriétés d’exception";
        document.getElementById("btn1").innerText = "Estimation privée";
        document.getElementById("btn2").innerText = "Découvrir";

        document.getElementById("about-title").innerText = "Une vision du luxe moderne";
        document.getElementById("about-text").innerText = "Nous transformons chaque propriété en expérience unique.";

        document.getElementById("services-title").innerText = "Nos services";
        document.getElementById("s1").innerText = "Stratégie premium";
        document.getElementById("s2").innerText = "Expérience voyageurs";
        document.getElementById("s3").innerText = "Entretien hôtelier";
        document.getElementById("s4").innerText = "Gestion complète";

        document.getElementById("contact-title").innerText = "Entrer en relation";
        document.getElementById("contact-sub").innerText = "Estimation sous 24h";
        document.getElementById("submit").innerText = "Envoyer";

    } else {
        document.getElementById("hero-title").innerText = "Excellence in Marrakech";
        document.getElementById("hero-sub").innerText = "High-end concierge for exceptional properties";
        document.getElementById("btn1").innerText = "Private estimation";
        document.getElementById("btn2").innerText = "Discover";

        document.getElementById("about-title").innerText = "A modern vision of luxury";
        document.getElementById("about-text").innerText = "We transform each property into a unique experience.";

        document.getElementById("services-title").innerText = "Our services";
        document.getElementById("s1").innerText = "Premium strategy";
        document.getElementById("s2").innerText = "Guest experience";
        document.getElementById("s3").innerText = "Hotel housekeeping";
        document.getElementById("s4").innerText = "Full management";

        document.getElementById("contact-title").innerText = "Get in touch";
        document.getElementById("contact-sub").innerText = "Estimate within 24h";
        document.getElementById("submit").innerText = "Send";
    }
}

function sendToWhatsApp() {
    var name = document.getElementById("name").value;
    var phone = document.getElementById("phone").value;
    var message = document.getElementById("message").value;

    var phoneNumber = "212600000000";

    var textFR = "Nouvelle demande:%0A Nom: " + name + "%0A Téléphone: " + phone + "%0A Projet: " + message;
    var textEN = "New request:%0A Name: " + name + "%0A Phone: " + phone + "%0A Project: " + message;

    var finalText = (lang === "fr") ? textFR : textEN;

    window.open("https://wa.me/" + phoneNumber + "?text=" + finalText, "_blank");
}

</script>

</body>
</html>