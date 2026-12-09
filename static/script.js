fetch("/api/recettes")
    .then(response => response.json())
    .then(recettes => {
        const liste = document.getElementById("recettes");
        const recherche = document.getElementById("recherche");
        const filtrePays = document.getElementById("filtrePays");
        const filtreType = document.getElementById("filtreType");
        const filtreRegime = document.getElementById("filtreRegime");
        const connecte = estConnecte;

        console.log("Utilisateur connecté :", connecte);

        // Faire fonctionner les étoiles
        function activerEtoiles(conteneur) {
            conteneur.querySelectorAll(".etoiles span").forEach(etoile => {
                etoile.addEventListener("click", (event) => {
                    event.stopPropagation();

                    const note = Number(etoile.dataset.note);
                    const etoiles = etoile.parentElement.querySelectorAll("span");

                    etoiles.forEach(e => {
                        e.style.color = Number(e.dataset.note) <= note ? "#f1c40f" : "#ccc";
                    });

                    console.log("Note choisie :", note);
                });
            });
        }

        function afficherRecettes(listeRecettes) {
            liste.innerHTML = "";

            listeRecettes.forEach(recette => {
                liste.innerHTML += `
                    <article class="carte-recette">
                        <h3>${recette.nom}</h3>
                        <p>Pays : ${recette.paysOrigine}</p>
                        <p>Type : ${recette.typePlat}</p>
                        <p>${recette.description}</p>

                        ${connecte ? `
                            <div class="notation">
                                <p>Donner une note :</p>
                                <div class="etoiles">
                                    <span data-note="1">★</span>
                                    <span data-note="2">★</span>
                                    <span data-note="3">★</span>
                                    <span data-note="4">★</span>
                                    <span data-note="5">★</span>
                                </div>
                            </div>
                        ` : ""}

                        <p>Note moyenne : ${recette.note}/5</p>
                    </article>
                `;
            });

            // Activer les étoiles des cartes
            if (connecte) {
                activerEtoiles(liste);
            }

            // Ouvrir les détails d'une recette
            document.querySelectorAll(".carte-recette").forEach((carte, index) => {
                carte.addEventListener("click", () => {
                    ouvrirRecette(listeRecettes[index]);
                });
            });
        }

        function ouvrirRecette(recette) {
            const modal = document.getElementById("recetteModal");
            const detail = document.getElementById("detailRecette");

            let favoris = JSON.parse(localStorage.getItem("favoris")) || [];
            const idRecette = String(recette.id);
            const estFavori = favoris.includes(idRecette);

            detail.innerHTML = `
                <h2>${recette.nom}</h2>
                <p>Proposée par : ${recette.user}</p>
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

                ${connecte ? `
                    <div class="notation">
                        <p>Donner une note :</p>
                        <div class="etoiles">
                            <span data-note="1">★</span>
                            <span data-note="2">★</span>
                            <span data-note="3">★</span>
                            <span data-note="4">★</span>
                            <span data-note="5">★</span>
                        </div>
                    </div>
                ` : ""}

                <p>Note moyenne : ${recette.note}/5</p>

                ${connecte ? `
                    <button id="btnFavori">
                        ${estFavori ? "♥ Retirer des favoris" : "♡ Ajouter aux favoris"}
                    </button>
                ` : ""}
            `;

            modal.style.display = "block";

            // Activer les étoiles dans les détails
            if (connecte) {
                activerEtoiles(detail);

                // Ajouter ou retirer des favoris
                document.getElementById("btnFavori").addEventListener("click", () => {
                    let favoris = JSON.parse(localStorage.getItem("favoris")) || [];

                    if (favoris.includes(idRecette)) {
                        favoris = favoris.filter(id => id !== idRecette);
                    } else {
                        favoris.push(idRecette);
                    }

                    localStorage.setItem("favoris", JSON.stringify(favoris));

                    document.getElementById("btnFavori").textContent =
                        favoris.includes(idRecette)
                            ? "♥ Retirer des favoris"
                            : "♡ Ajouter aux favoris";
                });
            }
        }

        // Fermer la fenêtre
        document.getElementById("fermerModal").addEventListener("click", () => {
            document.getElementById("recetteModal").style.display = "none";
        });

        document.getElementById("recetteModal").addEventListener("click", (event) => {
            if (event.target.id === "recetteModal") {
                document.getElementById("recetteModal").style.display = "none";
            }
        });

        // Recherche et filtres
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
