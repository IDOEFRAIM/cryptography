# Optimisation et Pilotage Dynamique de Moteurs FHE (tfhe-go)

Ce dépôt présente une étude méthodologique sur la caractérisation et l'optimisation de la latence des moteurs de cryptographie homomorphe (TFHE), basée sur la bibliothèque `tfhe-go`. 

L'objectif est de dépasser la simple utilisation statique des paramètres cryptographiques pour tendre vers un **pilotage autonome** capable de respecter des contraintes de service (SLA) en temps réel.

## Étude de cas : Le Trilemme du FHE
Le déploiement industriel du FHE est limité par une relation non-linéaire entre trois variables : 
1. **La Sécurité** (Dimension LWE)
2. **La Performance** (Latence d'exécution)
3. **Le Coût** (Consommation de ressources Cloud)

Ce projet propose une approche de **"Jumeau Numérique"** pour modéliser ces interactions.

## Structure du Projet
- `dataset.csv` : Data de mesures (24 000 configurations).
- `main.go` : Fichier nous ayant permet de collecter nos donnees.
- `tfhr.ypnb` : Travail accompli

## Résultats Clés
L'analyse montre que la latence ne croît pas linéairement avec la sécurité :
,ce qui est assez intuitif
*Figure : Évolution de la latence et des coûts cloud en fonction de la dimension LWE.*

## Méthodologie
- **Modélisation :** Utilisation d'un modèle Gradient Boosting pour capturer les non-linéarités complexes du moteur `tfhe-go`.
- **Régulation :** Développement d'un environnement de contrôle en boucle fermée (Closed-Loop Control) où un agent RL ajuste dynamiquement `lwe_dim` et `pbs_per_sample` pour maintenir le système sous le seuil critique de 200ms.

## Installation & Utilisation
```bash
# Clone le dépôt
git clone https://github.com/IDOEFRAIM/cryptography
