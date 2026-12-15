# Requisits: històries d'usuari

> Aquest document llista les històries d'usuari de l'aplicació, agrupades per àmbit. El seguiment (estat, criteris
> d'acceptació detallats i planificació) és a Taiga. El document de context del producte és el [README](../README.md).

## Abast del producte

**Sí (IS):** descobrir i planificar activitats culturals de Catalunya a partir de dades obertes; mapa i llistat amb
cerca i filtres; fitxa d'activitat; agenda personal amb recordatoris; recomanacions i test d'interessos; assistent
per text o per veu; amistats i xat per activitat; activitats creades per usuaris; valoracions; exportació a Google
Calendar; esdeveniments astronòmics de Talaia; moderació; bloqueig d'usuaris; nivells d'experiència.

**No (IS NOT):** venda d'entrades o pagaments; navegació GPS; reserves o gestió d'aforament. Apuntar-se és una
intenció d'assistir, no una compra.

## Gestió d'usuaris

- Iniciar sessió, registrar-se i tancar la sessió
- Eliminar el compte
- Recuperar la contrasenya
- Editar les dades del compte
- Cercar un usuari i veure'n el perfil
- Enviar, acceptar i rebutjar sol·licituds d'amistat
- Eliminar un amic i veure la meva llista d'amistats
- Bloquejar un usuari

## Assistent

- Demanar recomanacions a l'assistent
- Parlar amb l'assistent per veu

## Notificacions

- Rebre notificacions quan s'acosten esdeveniments
- Rebre notificacions quan un amic s'apunta a un esdeveniment
- Rebre notificacions amb recomanacions d'esdeveniments
- Configurar i filtrar les notificacions
- Rebre notificació d'una sol·licitud d'amistat i de la seva acceptació
- Rebre notificació quan es cancel·la un esdeveniment
- Rebre notificació en pujar de nivell
- Rebre les notificacions com a push al mòbil

## Gestió d'esdeveniments

- Veure un mapa amb els esdeveniments
- Veure la llista d'esdeveniments, filtrar-la i cercar-hi
- Clicar un esdeveniment per veure'n els detalls
- Apuntar-se i desapuntar-se d'un esdeveniment
- Xatejar amb les persones apuntades a l'esdeveniment
- Fer i repetir el test d'interessos
- Veure la llista d'esdeveniments recomanats
- Crear, editar i cancel·lar un esdeveniment no oficial, amb cartell
- Valorar un esdeveniment

## Configuració

- Canviar l'idioma (català, castellà, anglès)
- Canviar entre mode fosc i clar
- Configurar la visibilitat dels meus esdeveniments
- Activar o desactivar el push

## Calendari

- Visualitzar el calendari
- Exportar-lo al calendari de Google

## Administració i moderació

- Denunciar un usuari o un esdeveniment no oficial
- Consultar denúncies (moderadors)
- Desactivar i reactivar un compte (moderadors)
- Retirar un esdeveniment no oficial (moderadors)
- Revisar esdeveniments no oficials, amb alertes automàtiques de text i d'imatge (moderadors)

## Gamificació

- Valorar l'organitzador d'un esdeveniment i veure'n la fiabilitat
- Modificar o eliminar la meva valoració
- Rebre un recordatori per valorar un esdeveniment
- Confirmar l'assistència a una activitat
- Guanyar experiència, veure el nivell i el progrés, i consultar-ne l'historial
- Personalitzar el perfil segons el nivell

## Integracions amb altres equips

- **Talaia** ens proveeix esdeveniments astronòmics.
- **Mobilicat** consumeix el nostre factor de congestió (`POST /api/v1/congestion/estimate`).

## Requisits no funcionals destacats

- Resposta de l'assistent en menys de 10 s (límit intern de 8 s) i de l'API en menys de 0,5 s en general.
- Fallada aïllada: la caiguda d'un servei extern només afecta la funcionalitat que en depèn.
- Secrets només al backend; RLS a la base de dades; capçaleres de seguretat a totes les respostes.
- Accessibilitat WCAG 2.1 AA i idiomes `ca`, `es`, `en` al client.
