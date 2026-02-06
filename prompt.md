write your comprehensive plan as DOCS_AMP.MD on how to build an http-based mp3 player that has the following features:

- modal to choose a folder containing mp3 files
- based on the mp3 file name, get the lyrics via API call to google.com/search?q=parameters_from_the_file_name

e.g. 

filename - chris daughtry home lyrics.mp3 
search - https://www.google.com/search?q=chris+daughtry+home+lyrics

then get the first AI-generated response from google

if you have better suggestions, let me know

- store the lyrics to modernc sqlite subject to human approval if the lyrics is accurate (create workflow for this)

- get the lyrics on initial play only, then store to sqlite db

Requirements:

- use golang and chi framework
- use plain html, css,js (no framework)
- use modernc sqlite

UI Design:

- emulate Celluloid player minimal UI
- right sidebar list the mp3 files
- left sidebar displays the entire lyrics based on currently playing file
- has dark/light mode
- bottom bar controls: 
    - previous
    - pause/play toggle
    - next
    - time lapsed
    - randomize
    - metadata (analyze the list of mp3 files and categorize its music genre and respective artist as tags)

- tag bar controls: allow me to enter any number of tags based on metadata



---------------
make LRCLIB primary with Google as fallback
rely primarily on ID3 metadata and fall back to filename heuristics
recurse subfolders
left panel should be wider but should be sizable with a vertical line control

I would like to streamline the metadata workflow, recommend your suggestions. The goal is to make this process minimal, efficient and fun


--------------
git tag -a v0.1.0 -m "initial commit"
git tag -a v0.1.1 -m "display tags as genre"
git tag -a v0.1.2 -m "sync timed lyrics"
git tag -a v0.1.3 -m "import lrclib url"
git tag -a v0.1.4 -m "delete song and lyrics"
git tag -a v0.1.5 -m "multi select fix"
git tag -a v0.1.6 -m "sync timed lyrics fix, import lyrics"
git tag -a v0.1.7 -m "modernize look and feel"
git tag -a v0.1.8 -m "embed UI"
git push origin --tags



----
import URL
https://lrclib.net/api/search?q=gusto+zack+tabudlo
