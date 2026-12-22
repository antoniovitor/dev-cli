# Preserve sandbox ports in service URLs

Developers often run several copies of an application with the same port configuration. Each sandbox gets a local hostname and each service keeps its sandbox port in the URL by default, so developers can switch copies by changing only the hostname. An explicit mapping such as `-p 8080:3000` selects port 8080 for the URL.
