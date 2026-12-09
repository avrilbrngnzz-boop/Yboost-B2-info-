fetch("/api/recettes")
    .then(response => response.json())
    .then(recettes => {
        const listeFavoris = document.getElementById("listeFavoris");

        let favoris = JSON.parse(localStorage.getItem("favoris")) || [];
        //function affiche favoris dans profil
        function afficherFavoris() {
            listeFavoris.innerHTML = "";

            const recettesFavorites = recettes.filter(recette =>
                favoris.includes(String(recette.id))
            );

            if (recettesFavorites.length === 0) {
                listeFavoris.innerHTML = "<p>Vous n'avez pas encore de recettes favorites.</p>";
                return;
            }

            recettesFavorites.forEach(recette => { //mets la recette en favoris 
                listeFavoris.innerHTML += `
                    <article class="carte-recette">
                        <h3>${recette.nom}</h3>
                        <p>Pays : ${recette.paysOrigine}</p>
                        <p>Type : ${recette.typePlat}</p>
                        <p>${recette.description}</p>
                        <p>Note : ${recette.note}/5</p>
                        <button class="btn-retirer" data-id="${recette.id}">
                            ♥ Retirer des favoris
                        </button>
                    </article>
                `;
            });

            document.querySelectorAll(".btn-retirer").forEach(bouton => { //retirer la recette des favoris 
                bouton.addEventListener("click", () => {
                    const idRecette = bouton.dataset.id;

                    favoris = favoris.filter(id => id !== idRecette);

                    localStorage.setItem("favoris", JSON.stringify(favoris));

                    afficherFavoris();
                });
            });
        }

        afficherFavoris();
    });
