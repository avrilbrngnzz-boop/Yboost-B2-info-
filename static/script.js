
fetch("/api/recettes")
    .then(response => response.json())
    .then(recettes => {
        const liste = document.getElementById("recettes");
        const recherche = document.getElementById("recherche");
        const filtrePays = document.getElementById("filtrePays");
        const filtreType = document.getElementById("filtreType");
        const filtreRegime = document.getElementById("filtreRegime");

        function afficherRecettes(listeRecettes) {
    liste.innerHTML = "";

    listeRecettes.forEach(recette => {
        liste.innerHTML += `
            <article class="carte-recette">
                <h3>${recette.nom}</h3>
                <p>Pays : ${recette.paysOrigine}</p>
                <p>Type : ${recette.typePlat}</p>
                <p>${recette.description}</p>
                <p>Note : ${recette.note}/5</p>
            </article>
        `;
    });

    document.querySelectorAll(".carte-recette").forEach((carte, index) => {
        carte.addEventListener("click", () => {
            ouvrirRecette(listeRecettes[index]);
        });
    });
}
        
          

        function ouvrirRecette(recette) {
    const modal = document.getElementById("recetteModal");
    const detail = document.getElementById("detailRecette");

    detail.innerHTML = `
        <h2>${recette.nom}</h2>
        <p>Pays : ${recette.paysOrigine}</p>
        <p>Type : ${recette.typePlat}</p>
        <p>Régime : ${recette.regime}</p>
        <p>${recette.description}</p>

        <h3>Ingrédients</h3>
        <ul>
            ${recette.ingredients.map(ingredient => `<li>${ingredient}</li>`).join("")}
        </ul>

        <h3>Préparation</h3>
        <p>${recette.preparation || "Aucune préparation renseignée."}</p>
    `;

    modal.style.display = "block";
}

document.getElementById("fermerModal").addEventListener("click", () => {
    document.getElementById("recetteModal").style.display = "none";
});

        function filtrerRecettes() {
            const texte = recherche.value.toLowerCase();

            const resultats = recettes.filter(recette =>
                (recette.nom.toLowerCase().includes(texte) ||
                recette.paysOrigine.toLowerCase().includes(texte) ||
                recette.ingredients.join(" ").toLowerCase().includes(texte)) &&
                (filtrePays.value === "" || recette.paysOrigine === filtrePays.value) &&
                (filtreType.value === "" || recette.typePlat === filtreType.value) &&
                (filtreRegime.value === "" || recette.regime === filtreRegime.value)
            );

            afficherRecettes(resultats);
        }

        recherche.addEventListener("input", filtrerRecettes);
        filtrePays.addEventListener("change", filtrerRecettes);
        filtreType.addEventListener("change", filtrerRecettes);
        filtreRegime.addEventListener("change", filtrerRecettes);

        afficherRecettes(recettes);
    });
