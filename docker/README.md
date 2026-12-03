# Docker – Azure/DevOps Learning Labs

## Lesson 1 – Docker Fundamentals

### What is Docker?

Docker is a containerization platform that packages applications and their dependencies into isolated containers.

Containers share the host Linux kernel, unlike virtual machines that run their own guest operating system and kernel.

### Docker Components

- Docker Engine: Manages containers, images, networks, and volumes.
- Dockerfile: Instructions for building a Docker image.
- Docker Image: An immutable application template.
- Docker Container: An instance created from an image.
- Docker Hub: A public container image registry.

### First Container

Commands:

    docker run hello-world
    docker images
    docker ps
    docker ps -a

The hello-world container prints a message and exits.

Exit code 0 means the process completed successfully.

### Running Nginx

    docker run -d --name nginx-lab -p 8080:80 nginx:alpine

Explanation:

- docker run: Creates and starts a container.
- -d: Detached mode.
- --name: Assigns a container name.
- -p 8080:80: Maps host port 8080 to container port 80.
- nginx:alpine: Nginx image based on Alpine Linux.

Verification:

    docker ps
    curl -I http://localhost:8080

Expected HTTP response: 200 OK.

### Inspecting Containers

    docker exec -it nginx-lab /bin/sh

Inside the container:

    hostname
    cat /etc/os-release
    ps
    ls -l /usr/share/nginx/html/
    cat /usr/share/nginx/html/index.html
    exit

The Nginx master process runs as PID 1.

When the main process exits, the container stops.

Exiting an additional shell started with docker exec does not stop the container.

### Container Lifecycle

    docker logs nginx-lab
    docker stop nginx-lab
    docker ps -a
    docker start nginx-lab
    docker stop nginx-lab
    docker rm nginx-lab

Important:

- docker run creates a new container.
- docker start starts an existing container.
- docker stop stops a running container.
- docker rm removes a container.
- docker rmi removes an image.
- docker logs displays container logs.
- docker exec runs commands inside an active container.

Removing a container does not remove its image.

---

## Lesson 2 – Dockerfile, Custom Images and Versioning

### Project Structure

    docker/
    ├── README.md
    └── dockerfile-lab/
        ├── Dockerfile
        └── index.html

### Dockerfile

Our Dockerfile:

    FROM nginx:alpine

    COPY index.html /usr/share/nginx/html/index.html

    EXPOSE 80

Explanation:

- FROM: Defines the base image.
- COPY: Copies index.html from the build context into the image.
- EXPOSE: Documents the container's listening port (80).
- EXPOSE does not publish the port to the host.
- Dockerfile instructions are used to construct the final image.

### Building a Custom Image

Navigate to the project:

    cd ~/workspace/azure-learning-labs/docker/dockerfile-lab

Build the first version:

    docker build -t devops-nginx:v1 .

Explanation:

- docker build: Builds a Docker image.
- -t: Assigns an image name and tag.
- devops-nginx: Image repository name.
- v1: Image version tag.
- . : Current directory is the build context.

The build context contains files Docker can access during the build.

Building an image does not start a container.

### Running Our Application

    docker run -d --name devops-web -p 8080:80 devops-nginx:v1

Verification:

    docker ps
    curl http://localhost:8080

Expected heading:

    <h1>My First Docker Image</h1>

### Docker Image Layers and Build Cache

Docker builds images using reusable layers.

When a build step and its inputs have not changed,
Docker may reuse a cached result.

This reduces unnecessary build work.

During this lab, Docker used the legacy builder and
displayed a deprecation warning.

BuildKit and Buildx will be covered in a later lesson.

### Creating Version 2

Update the HTML file:

    sed -i 's/My First Docker Image/My Docker Image - Version 2/' index.html

Build version 2:

    docker build -t devops-nginx:v2 .

List the images:

    docker images devops-nginx

Our image IDs:

- devops-nginx:v1: cf7e81db6a64
- devops-nginx:v2: 32bd9bf67c81

The two images contain different versions of the HTML page.

Image tags are mutable references, so production deployments
can use image digests for stronger version guarantees.

### Running Two Versions Simultaneously

Version 1:

    docker run -d --name devops-web -p 8080:80 devops-nginx:v1

Version 2:

    docker run -d --name devops-web-v2 -p 8081:80 devops-nginx:v2

Verification:

    docker ps

    curl -s http://localhost:8080 | grep '<h1>'
    curl -s http://localhost:8081 | grep '<h1>'

Expected results:

Port 8080:

    <h1>My First Docker Image</h1>

Port 8081:

    <h1>My Docker Image - Version 2</h1>

Both containers listen on port 80 internally.

Different host ports allow both containers to run simultaneously.

### Updating the Application

Stop and remove the old container:

    docker stop devops-web
    docker rm devops-web

Create a new container using version 2:

    docker run -d --name devops-web -p 8080:80 devops-nginx:v2

Verification:

    curl -s http://localhost:8080 | grep '<h1>'

Expected:

    <h1>My Docker Image - Version 2</h1>

The existing container was replaced instead of modified.

This demonstrates an immutable deployment approach.

The manual replacement causes a short service interruption.

Production systems can use reverse proxies, load balancers,
or Kubernetes rolling updates to reduce downtime.

### Cleanup

    docker stop devops-web devops-web-v2
    docker rm devops-web devops-web-v2

    docker ps -a
    docker images

Removing containers does not automatically remove their images.

### Key DevOps Lessons

1. Dockerfiles define reproducible image builds.
2. Images are templates used to create containers.
3. A single image can run in multiple containers.
4. Image tags help identify application versions.
5. Building a new image does not update existing containers.
6. Containers can run different application versions simultaneously.
7. Port mapping connects host ports to container ports.
8. Build cache improves build efficiency.
9. Container replacement is a foundation of immutable deployments.
10. Docker images can be published to registries and deployed through CI/CD.

### Connection to Our Azure/DevOps Roadmap

These concepts will later be used with:

- GitHub Actions for automated Docker builds.
- Azure Container Registry (ACR) for image storage.
- Kubernetes for container orchestration.
- Azure Kubernetes Service (AKS) for managed Kubernetes.
- Terraform for provisioning the required Azure infrastructure.

---

## Lesson 3 – Docker Volumes and Persistent Storage

### Why Persistent Storage Matters

Containers have a writable layer that exists for the lifetime
of the container.

Stopping and restarting a container preserves its writable layer.

Removing the container deletes that writable layer.

Applications requiring persistent data should use appropriate
external storage, such as Docker volumes or bind mounts.

### Named Volumes

Create a Docker-managed volume:

    docker volume create devops-data

List and inspect volumes:

    docker volume ls
    docker volume inspect devops-data

In our environment, Docker reported this mountpoint:

    /var/lib/docker/volumes/devops-data/_data

The mountpoint is managed by Docker Engine.

Start a container with the volume:

    docker run -dit --name volume-lab \
      -v devops-data:/data alpine:latest sh

Write data:

    docker exec volume-lab sh -c \
      'echo "Hello from Docker Volume!" > /data/test.txt'

Read data:

    docker exec volume-lab cat /data/test.txt

Remove the container:

    docker stop volume-lab
    docker rm volume-lab

Read the same data from a new container:

    docker run --rm --name volume-lab-new \
      -v devops-data:/data alpine:latest cat /data/test.txt

Result:

    Hello from Docker Volume!

The data survived because it was stored in the named volume,
not in the removed container's writable layer.

The --rm option automatically removes the temporary container
when its main process exits. It does not remove the named volume.

### Bind Mounts

A bind mount maps a specific host directory into a container.

Create a directory and file on the WSL2 host:

    mkdir -p ~/workspace/docker-bind-lab

    echo "Hello from WSL2 Host!" \
      > ~/workspace/docker-bind-lab/message.txt

Read the host file from a container:

    docker run --rm --name bind-lab \
      -v ~/workspace/docker-bind-lab:/data \
      alpine:latest cat /data/message.txt

Modify the host file from a container:

    docker run --rm --name bind-lab \
      -v ~/workspace/docker-bind-lab:/data \
      alpine:latest \
      sh -c 'echo "Modified from Docker Container!" > /data/message.txt'

Verify on the host:

    cat ~/workspace/docker-bind-lab/message.txt

Result:

    Modified from Docker Container!

The host and container accessed the same underlying file.

### Named Volume vs Bind Mount

Named volume:

    -v devops-data:/data

Bind mount:

    -v /home/tomislav/workspace/docker-bind-lab:/data

Both provide access to data outside the container's writable layer.

The main difference is storage management:

- Named volume: Docker manages the storage location.
- Bind mount: The user specifies the host directory.
- Named volumes are commonly used for database persistence.
- Bind mounts are commonly used for local development.

### Container Writable Layer

Start a container without a volume:

    docker run -dit --name no-volume-lab alpine:latest sh

Create a file:

    docker exec no-volume-lab sh -c \
      'echo "Important application data!" > /test.txt'

Stop and restart the container:

    docker stop no-volume-lab
    docker start no-volume-lab

Verify the file still exists:

    docker exec no-volume-lab cat /test.txt

Result:

    Important application data!

Remove the container:

    docker stop no-volume-lab
    docker rm no-volume-lab

Start a new container:

    docker run --rm --name no-volume-lab-new \
      alpine:latest sh -c 'ls -l /test.txt'

Result:

    ls: /test.txt: No such file or directory

The new container does not contain the deleted container's data.

### Important Storage Principles

1. docker stop does not delete container data.
2. docker start reuses an existing container.
3. docker rm deletes the container's writable layer.
4. Named volumes survive normal container removal.
5. Bind mounts use directories on the Docker host.
6. Multiple containers can reuse the same named volume.
7. Docker volumes are not automatically backed up.
8. Deleting a volume can permanently delete its data.
9. Persistent storage is essential for stateful applications.
10. Kubernetes provides PersistentVolumes and
    PersistentVolumeClaims for persistent storage management.

### Connection to Azure and Kubernetes

These concepts prepare us for:

- PostgreSQL and other stateful containerized applications.
- Kubernetes PersistentVolumes (PV).
- Kubernetes PersistentVolumeClaims (PVC).
- Azure Disk and Azure Files storage.
- Stateful workloads in Azure Kubernetes Service (AKS).

---

## Lesson 4 – Docker Networking

### Why Docker Networking Matters

Docker networking allows containers to communicate with each
other, with the Docker host, and with external services.

A typical application may contain multiple components:

- Frontend: receives requests from users.
- Backend: processes application requests.
- Database: stores application data.

Docker networks allow us to control which containers share
network connectivity.

### Docker Network Drivers

Docker supports several networking drivers.

- bridge: commonly used for containers on one Docker host.
- host: shares the Docker host's network namespace on Linux.
- none: disables normal network connectivity.
- overlay: supports networking across multiple Docker hosts,
  commonly in Docker Swarm environments.

In this lesson, we used user-defined bridge networks.

### Lab 1 – Create and Inspect a Docker Network

List existing networks:

    docker network ls

Create a user-defined bridge network:

    docker network create devops-network

Inspect its configuration:

    docker network inspect devops-network

Our Docker network received:

    Network: 172.18.0.0/16
    Gateway: 172.18.0.1
    Driver: bridge

Docker automatically allocated this subnet.

The network initially contained no containers.

### Lab 2 – Container-to-Container Communication

Start two Alpine containers on the same network:

    docker run -dit --name container-a \
      --network devops-network alpine:latest sh

    docker run -dit --name container-b \
      --network devops-network alpine:latest sh

List running containers:

    docker ps

Inspect their IP addresses:

    docker inspect -f \
      '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' \
      container-a

    docker inspect -f \
      '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' \
      container-b

Observed IP addresses:

    container-a: 172.18.0.2
    container-b: 172.18.0.3

Test communication:

    docker exec container-a ping -c 4 container-b

    docker exec container-b ping -c 4 container-a

Both tests succeeded with 0% packet loss.

### Docker DNS

User-defined Docker bridge networks provide automatic
container-name resolution through Docker's embedded DNS.

For example:

    docker exec container-a ping -c 4 container-b

Docker resolves the name container-b to its IP address.

Applications should generally use stable service names
rather than hardcoded container IP addresses.

Container IP addresses may change when containers are recreated.

### Lab 3 – Network Separation

Create a second network:

    docker network create isolated-network

Start another container:

    docker run -dit --name container-c \
      --network isolated-network alpine:latest sh

Attempt to resolve container-c from container-a:

    docker exec container-a ping -c 3 container-c

Observed result:

    ping: bad address 'container-c'

The containers did not share a user-defined network,
so container-a could not resolve container-c by name.

Connect container-c to devops-network:

    docker network connect devops-network container-c

Repeat the test:

    docker exec container-a ping -c 3 container-c

The test succeeded with 0% packet loss.

Container-c was reachable at 172.18.0.4.

### Lab 4 – Multiple Networks per Container

Inspect container-c:

    docker inspect -f \
      '{{json .NetworkSettings.Networks}}' container-c

Display network names and IP addresses:

    docker inspect -f \
      '{{range $name, $network := .NetworkSettings.Networks}}{{printf "%s -> %s\n" $name $network.IPAddress}}{{end}}' \
      container-c

Observed results:

    devops-network -> 172.18.0.4
    isolated-network -> 172.19.0.2

List containers connected to each network:

    docker network inspect -f \
      '{{range .Containers}}{{println .Name .IPv4Address}}{{end}}' \
      devops-network

    docker network inspect -f \
      '{{range .Containers}}{{println .Name .IPv4Address}}{{end}}' \
      isolated-network

A container can have multiple network interfaces and IP
addresses when connected to multiple Docker networks.

Connecting a container to two networks does not automatically
make it a router between those networks.


### Lab 5 – Frontend, Backend and Database Networking

We simulated a three-tier architecture using Alpine containers.

Network design:

    frontend-network:
      frontend
      backend

    backend-network:
      backend
      database

The backend container was connected to both networks.

Create networks:

    docker network create frontend-network
    docker network create backend-network

Start frontend:

    docker run -dit --name frontend \
      --network frontend-network alpine:latest sh

Start backend:

    docker run -dit --name backend \
      --network frontend-network alpine:latest sh

Connect backend to the second network:

    docker network connect backend-network backend

Start database:

    docker run -dit --name database \
      --network backend-network alpine:latest sh

Test frontend-to-backend communication:

    docker exec frontend ping -c 3 backend

Result:

    3 packets transmitted, 3 received, 0% packet loss

Test backend-to-database communication:

    docker exec backend ping -c 3 database

Result:

    3 packets transmitted, 3 received, 0% packet loss

Test frontend-to-database name resolution:

    docker exec frontend ping -c 3 database

Result:

    ping: bad address 'database'

Frontend and database did not share a Docker network.

This demonstrated Docker DNS visibility and network segmentation.

Important: DNS resolution failure alone is not a complete
network security test. Application connectivity should also
be tested using the relevant TCP ports.

### Docker Networking Cleanup

Remove lab containers:

    docker rm -f \
      container-a \
      container-b \
      container-c \
      frontend \
      backend \
      database

Remove lab networks:

    docker network rm \
      devops-network \
      isolated-network \
      frontend-network \
      backend-network

Verify cleanup:

    docker ps -a
    docker network ls
    docker volume ls

After cleanup, only the standard Docker networks remained:

    bridge
    host
    none

The named volumes devops-data and minikube were preserved.

### Important Docker Networking Principles

1. Docker containers can communicate over shared networks.
2. User-defined bridge networks provide embedded DNS.
3. Container names can resolve to IP addresses on shared networks.
4. Container IP addresses are not guaranteed to remain unchanged.
5. One container can connect to multiple Docker networks.
6. Each network connection can have its own IP address.
7. Network separation helps reduce unnecessary connectivity.
8. DNS failure does not by itself prove complete isolation.
9. Published ports are different from internal container networking.
10. Network configuration should follow least-privilege principles.

### Connection to Azure and Kubernetes

Docker networking provides useful foundations for understanding:

- Azure Virtual Networks and subnets.
- Network segmentation.
- Kubernetes Pods and Services.
- Kubernetes DNS-based service discovery.
- Kubernetes NetworkPolicies.
- Azure Kubernetes Service networking.

Docker bridge networking and Azure Virtual Networks are
different technologies, but they share important networking
concepts.

### Lesson 4 – Final Outcome

Successfully completed:

- Creating and inspecting Docker bridge networks.
- Assigning containers to specific networks.
- Inspecting container IP addresses.
- Testing communication using Docker DNS.
- Connecting running containers to additional networks.
- Simulating frontend, backend and database segmentation.
- Removing lab containers and networks safely.

Next lesson: Docker Compose.

---

# Lesson 5 – Docker Compose

## 1. Goal

Learn how to define, run, manage, and troubleshoot multi-container applications using Docker Compose.

Topics covered:
- Docker Compose V2 installation
- YAML configuration and services
- Container lifecycle management
- Default networks and Docker DNS
- Named volumes and persistent storage
- Data preservation and deletion
- Container startup versus application readiness

## 2. Docker Compose Installation

Environment:
- Ubuntu 22.04 LTS on WSL2
- Docker Engine 29.1.3
- Docker Compose V2 2.40.3
- Docker Buildx 0.30.1

Install the plugins from Ubuntu repositories:

```bash
sudo apt install -y docker-compose-v2 docker-buildx
```

Verify the installation:

```bash
docker compose version
docker buildx version
docker --version
docker info --format '{{.ServerVersion}}'
docker ps
```

Docker Compose defines and manages containerized applications through a YAML configuration file.

Instead of manually creating each container, network, and volume, we declare the desired application configuration and let Compose manage the resources.

Docker Buildx provides extended image-building functionality through BuildKit.

## 3. First Compose Project

Create the project directory:

```bash
cd ~/workspace/azure-learning-labs
mkdir -p docker/compose-lab
cd docker/compose-lab
```

Initial `compose.yaml`:

```yaml
services:
  web:
    image: nginx:alpine
    ports:
      - "8080:80"
```

Explanation:

- `services`: defines the application's services.
- `web`: logical service name.
- `image`: Docker image used to create the container.
- `ports`: publishes a container port on the host.
- `8080:80`: host port 8080 maps to container port 80.

Validate the configuration:

```bash
docker compose config
```

This command parses and normalizes the Compose configuration.

It may display additional settings such as the default network and expanded port mappings.

It does not start containers or create Docker resources.

Start the application:

```bash
docker compose up -d
```

The `up` command creates and starts the services. The `-d` option runs them in detached mode.

Verify:

```bash
docker compose ps
curl -I http://localhost:8080
docker network ls
```

Observed results:

- Container `compose-lab-web-1` started.
- Nginx returned HTTP 200 OK.
- Network `compose-lab_default` was created automatically.

Compose generally uses the project name as a prefix when naming its resources.

## 4. Compose Application Lifecycle

Stop the application:

```bash
docker compose stop
docker compose ps -a
docker network ls
```

`stop` stops the containers but preserves them and their network.

Restart existing containers:

```bash
docker compose start
docker compose ps
```

`start` starts existing containers without recreating them.

Remove the application:

```bash
docker compose down
docker compose ps -a
docker network ls
```

`down` removes the project's containers and default networks.

It does not remove named volumes by default.

| Command | Behavior |
|---|---|
| `docker compose up -d` | Creates or updates and starts services |
| `docker compose stop` | Stops existing containers |
| `docker compose start` | Starts existing containers |
| `docker compose ps` | Lists project containers |
| `docker compose down` | Removes project containers and networks |
| `docker compose down -v` | Also removes declared named volumes and anonymous volumes |

## 5. Multiple Services and Docker DNS

Extend `compose.yaml`:

```yaml
services:
  web:
    image: nginx:alpine
    ports:
      - "8080:80"

  client:
    image: alpine:latest
    command: sleep infinity
```

The `client` service uses Alpine Linux.

`sleep infinity` keeps the container running so we can execute commands inside it.

Validate and start:

```bash
docker compose config
docker compose up -d
docker compose ps
```

Test communication between services:

```bash
docker compose exec client wget -qO- http://web
```

Explanation:

1. `docker compose exec client` executes a command inside the running Alpine container.
2. `wget` sends an HTTP request to `http://web`.
3. Docker DNS resolves the service name `web` to the Nginx container's IP address.
4. Nginx returns its HTML page.

The service name is used instead of a hardcoded IP address.

Communication between the containers uses Nginx's internal port 80. The published host port 8080 is not needed for this connection.

Inspect the network:

```bash
docker network inspect compose-lab_default
```

Observed addresses:

- `compose-lab-client-1`: `172.18.0.2`
- `compose-lab-web-1`: `172.18.0.3`

These IP addresses are dynamically assigned and can change after recreation.

Both containers were connected to the automatically created `compose-lab_default` bridge network.

## 6. Persistent Storage with Named Volumes

Final `compose.yaml`:

```yaml
services:
  web:
    image: nginx:alpine
    ports:
      - "8080:80"
    volumes:
      - web-data:/usr/share/nginx/html

  client:
    image: alpine:latest
    command: sleep infinity

volumes:
  web-data:
```

There are two different uses of `volumes`:

1. The service-level `volumes` section mounts storage into the container.
2. The top-level `volumes` section declares the named volume managed by Compose.

The mapping:

```yaml
- web-data:/usr/share/nginx/html
```

means:

- `web-data`: logical Docker volume name.
- `/usr/share/nginx/html`: directory inside the Nginx container.

Compose creates a Docker volume named `compose-lab_web-data`.

This is Docker-managed storage, not a directory inside the Git repository.

Validate and start:

```bash
docker compose config
docker compose up -d
docker compose ps
docker volume ls
```

The lab confirmed that Compose created the volume and attached it to the Nginx container.

## 7. Writing Data to the Volume

Write a custom HTML page:

```bash
docker compose exec web sh -c \
  'echo "<h1>Docker Compose Persistent Storage Works!</h1>" > /usr/share/nginx/html/index.html'
```

Explanation:

- `docker compose exec web`: executes a command in the running Nginx container.
- `sh -c`: executes the quoted command through a shell.
- `echo`: produces the HTML content.
- `>`: writes the content to the file, replacing its previous contents.
- `/usr/share/nginx/html/index.html`: file inside the mounted volume.

Verify:

```bash
curl http://localhost:8080
```

Observed response:

```html
<h1>Docker Compose Persistent Storage Works!</h1>
```

Although the file is accessed through the container filesystem, the data is stored in the Docker named volume.

## 8. Persistence After Container Removal

Remove the Compose application:

```bash
docker compose down
```

Check the volumes:

```bash
docker volume ls
```

The lab confirmed that `compose-lab_web-data` remained available.

Recreate the application:

```bash
docker compose up -d
```

Verify the HTML content:

```bash
curl http://localhost:8080
```

The custom HTML content remained available because the new container mounted the existing volume.

This demonstrates that named volume data is independent of the container lifecycle.

During the lab, the first HTTP request immediately after recreation returned:

```text
curl: (56) Recv failure: Connection reset by peer
```

A later request succeeded, and the Nginx logs showed:

```text
"GET / HTTP/1.1" 200 50
```

This is consistent with the application not yet being ready when the first request was sent, although the output alone does not prove the exact cause.

A running container does not necessarily mean its application is ready to serve requests.

In production, application readiness can be monitored using health checks.

## 9. Removing Persistent Data

Remove containers, networks, and volumes:

```bash
docker compose down -v
docker volume ls
```

The lab confirmed that `compose-lab_web-data` was removed.

Existing unrelated volumes, including `devops-data` and `minikube`, remained available.

Recreate the application:

```bash
docker compose up -d
```

Verify:

```bash
curl http://localhost:8080
```

The original Nginx welcome page appeared:

```html
<h1>Welcome to nginx!</h1>
```

The custom HTML content was no longer available because its volume had been deleted.

When a new empty named volume is mounted over a non-empty directory in the image, Docker normally copies the directory's initial contents into that volume.

Important distinction:

- `docker compose down` preserves named volumes.
- `docker compose down -v` removes declared named volumes and anonymous volumes attached to the project's containers.

Be careful with `down -v`, especially when working with databases and other stateful applications.

## 10. Final Cleanup

Clean up the Compose lab:

```bash
docker compose down -v
docker compose ps -a
docker volume ls
```

Verified results:

- Both Compose containers removed.
- Compose network removed.
- Compose named volume removed.
- Existing `devops-data` and `minikube` volumes preserved.
- `compose.yaml` retained for version control.

## 11. Key Takeaways

Docker Compose provides a declarative way to manage containerized applications.

Important concepts:

- Application services are defined in `compose.yaml`.
- Compose creates and manages containers and networks.
- Services can communicate using Docker DNS and service names.
- Published host ports are separate from internal container ports.
- Named volumes preserve data independently of containers.
- `down` and `down -v` have different effects on persistent data.
- Container startup and application readiness are different concepts.
- Compose configurations can be version-controlled in Git.

---

# Lesson 6 – Docker Registry & Image Publishing

## 1. Goal

Learn how to publish a custom Docker image to a container registry and retrieve it for deployment.

Topics covered:

- Docker registries and repositories
- Docker image naming conventions
- Image tags and versioning
- Docker Hub authentication
- Publishing images with `docker push`
- Reusing Docker image layers
- Registry digests versus local Image IDs
- Retrieving images with `docker pull`
- Running an image retrieved from a registry
- Container cleanup and image persistence

## 2. What Is a Docker Registry?

A Docker registry is a service that stores and distributes container images.

Examples include:

- Docker Hub
- Azure Container Registry (ACR)
- GitHub Container Registry (GHCR)
- Amazon Elastic Container Registry (ECR)

Docker Hub is the default registry used by Docker when no registry hostname is specified.

A registry allows developers and CI/CD systems to share container images without rebuilding them on every deployment server.

Typical workflow:

```text
Developer workstation
        |
        | docker build
        v
Local Docker image
        |
        | docker tag
        v
Registry-compatible image name
        |
        | docker push
        v
Docker Hub
        |
        | docker pull
        v
Deployment server
        |
        | docker run
        v
Running application
```

In production, this workflow can be automated through GitHub Actions, Azure DevOps Pipelines, or other CI/CD tools.

## 3. Existing Docker Image

We reused the custom Nginx image created in Lesson 2.

Verify local images:

```bash
docker image ls
```

Relevant images:

```text
devops-nginx:v1
devops-nginx:v2
nginx:alpine
```

The Dockerfile from Lesson 2:

```dockerfile
FROM nginx:alpine

COPY index.html /usr/share/nginx/html/index.html

EXPOSE 80
```

Explanation:

- `FROM nginx:alpine` selects the base image.
- `COPY` adds our custom HTML page to the image.
- `EXPOSE 80` documents the container's listening port.

The `EXPOSE` instruction does not automatically publish a port on the host.

The existing image was:

```text
devops-nginx:v2
Image ID: 32bd9bf67c81
```

We reused this image instead of rebuilding it.

## 4. Understanding Docker Image Names

A Docker image reference commonly uses this format:

```text
[registry-host/]namespace/repository:tag
```

For our Docker Hub repository:

```text
tomislav1989/devops-nginx:v2
```

Components:

| Component | Value | Purpose |
|---|---|---|
| Registry | docker.io | Docker Hub |
| Namespace | tomislav1989 | Docker Hub account |
| Repository | devops-nginx | Image repository |
| Tag | v2 | Image version reference |

The fully qualified reference is:

```text
docker.io/tomislav1989/devops-nginx:v2
```

If a tag is omitted, Docker normally uses `latest`.

For example:

```bash
docker pull tomislav1989/devops-nginx
```

is interpreted as:

```bash
docker pull tomislav1989/devops-nginx:latest
```

However, `latest` does not automatically mean the newest application version.

It is simply a tag that can be assigned to an image.

For predictable deployments, explicit version tags or immutable digests are preferable.

## 5. Docker Image Tagging

We first created a temporary local tag:

```bash
docker tag devops-nginx:v2 registry-lab/devops-nginx:v2
```

Verify:

```bash
docker image ls
```

Both references had the same Image ID:

```text
devops-nginx:v2                 32bd9bf67c81
registry-lab/devops-nginx:v2    32bd9bf67c81
```

We verified the full Image IDs:

```bash
docker image inspect devops-nginx:v2 --format '{{.Id}}'

docker image inspect registry-lab/devops-nginx:v2 --format '{{.Id}}'
```

Both commands returned:

```text
sha256:32bd9bf67c81df589ab77eed0bfed46a34099f6ec4e27c8a98c15d3ab7a166fe
```

This proves that the two names refer to the same image.

Important:

`docker tag` does not rebuild the image or duplicate all of its layers.

It creates another reference to the existing image.

A separate `docker tag` command is unnecessary if the image was already built with the desired registry-compatible name.

For example:

```bash
docker build -t tomislav1989/devops-nginx:v2 ./docker/dockerfile-lab
```

would build the image with the correct name directly.

In our lab, we reused the existing image instead.

## 6. Docker Hub Repository

We created a separate Docker Hub repository for the learning project.

Repository:

```text
tomislav1989/devops-nginx
```

Docker Hub URL:

https://hub.docker.com/r/tomislav1989/devops-nginx

The repository is separate from other application repositories.

This helps keep learning projects organized and makes the published image easier to identify.

## 7. Authentication to Docker Hub

Authenticate using:

```bash
docker login --username tomislav1989
```

Observed result:

```text
Login Succeeded
```

Docker Hub supports Personal Access Tokens (PATs) for CLI authentication.

Do not put passwords or tokens into README files, Git repositories, or shell scripts committed to Git.

During the lab, Docker displayed this warning:

```text
WARNING! Your credentials are stored unencrypted in '/home/tomislav/.docker/config.json'.
```

This indicates that a credential helper was not configured.

A credential helper is recommended for safer local credential storage.

The Docker configuration file containing authentication data must not be committed to Git.

## 8. Tagging for Docker Hub

We added the Docker Hub repository name to the existing image:

```bash
docker tag devops-nginx:v2 tomislav1989/devops-nginx:v2
```

Verify:

```bash
docker image ls tomislav1989/devops-nginx
```

Observed Image ID:

```text
32bd9bf67c81
```

The image contents did not change.

Only an additional image reference was created.

## 9. Publishing with Docker Push

Publish the image:

```bash
docker push tomislav1989/devops-nginx:v2
```

Observed output included:

```text
The push refers to repository [docker.io/tomislav1989/devops-nginx]

0a8a679fd835: Pushed
a0d10c4778f6: Mounted from library/nginx
7c65737affdd: Mounted from library/nginx
75f1d9657d88: Mounted from library/alpine
```

The final output was:

```text
v2: digest: sha256:36a0f49e5d41aeecf599a153d0e57293d1501c655eda93514c5fe842ec21897c size: 2196
```

Explanation:

- `Pushed`: a layer was uploaded to Docker Hub.
- `Mounted from library/nginx`: Docker Hub reused an existing compatible layer.
- `Mounted from library/alpine`: another existing layer was reused.
- `digest`: identifies the published image manifest.

Docker images are composed of layers.

Layers are content-addressed, allowing registries to reuse identical data instead of uploading it repeatedly.

Our image was based on `nginx:alpine`, so many of its layers were already available in Docker Hub.

The custom application layer needed to be uploaded.

This layer-reuse mechanism reduces unnecessary network transfer and storage duplication.

## 10. Local Image ID Versus Registry Digest

Local Image ID:

```text
sha256:32bd9bf67c81df589ab77eed0bfed46a34099f6ec4e27c8a98c15d3ab7a166fe
```

Registry digest:

```text
sha256:36a0f49e5d41aeecf599a153d0e57293d1501c655eda93514c5fe842ec21897c
```

These values are different because they identify different objects.

The local Image ID identifies the image configuration.

The registry digest identifies the published manifest, or an image index in some multi-platform scenarios.

A tag such as `v2` is a human-readable reference and can potentially be reassigned.

A digest identifies specific registry content.

For deployments that must use exactly the same published image, a digest reference can be used:

```text
tomislav1989/devops-nginx@sha256:36a0f49e5d41aeecf599a153d0e57293d1501c655eda93514c5fe842ec21897c
```

This is especially useful in production CI/CD pipelines.

## 11. Removing a Local Image Tag

To simulate retrieving the image from a registry, we removed its Docker Hub tag locally:

```bash
docker image rm tomislav1989/devops-nginx:v2
```

Observed output:

```text
Untagged: tomislav1989/devops-nginx:v2
Untagged: tomislav1989/devops-nginx@sha256:36a0f49e5d41aeecf599a153d0e57293d1501c655eda93514c5fe842ec21897c
```

The underlying image remained available through other tags:

```text
devops-nginx:v2
registry-lab/devops-nginx:v2
```

Both references pointed to Image ID:

```text
32bd9bf67c81
```

Removing a local tag does not delete the published image from Docker Hub.

It also does not necessarily remove image layers if other local references still use them.

## 12. Retrieving the Image with Docker Pull

Download the published image:

```bash
docker pull tomislav1989/devops-nginx:v2
```

Observed output:

```text
v2: Pulling from tomislav1989/devops-nginx

Digest: sha256:36a0f49e5d41aeecf599a153d0e57293d1501c655eda93514c5fe842ec21897c

Status: Downloaded newer image for tomislav1989/devops-nginx:v2
```

Verify:

```bash
docker image ls tomislav1989/devops-nginx

docker image inspect tomislav1989/devops-nginx:v2 --format '{{.Id}}'
```

Observed Image ID:

```text
sha256:32bd9bf67c81df589ab77eed0bfed46a34099f6ec4e27c8a98c15d3ab7a166fe
```

The Image ID matched the original local image.

This confirms that the published image could be retrieved through Docker Hub.

Because the same image layers were still available locally, Docker did not necessarily need to download every layer again.

A separate machine with no cached layers would provide a more independent download test.

## 13. Running the Published Image

Start a container using the Docker Hub image reference:

```bash
docker run -d \
  --name registry-nginx-test \
  -p 8081:80 \
  tomislav1989/devops-nginx:v2
```

Explanation:

- `-d`: run in detached mode.
- `--name`: assign a readable container name.
- `-p 8081:80`: map host port 8081 to container port 80.
- `tomislav1989/devops-nginx:v2`: image reference.

We used port 8081 to avoid conflicts with previous labs using port 8080.

Verify:

```bash
docker ps --filter name=registry-nginx-test
```

Observed result:

```text
STATUS: Up
PORTS: 0.0.0.0:8081->80/tcp
NAME: registry-nginx-test
```

Test the application:

```bash
curl http://localhost:8081
```

Observed HTML:

```html
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Docker DevOps Lab</title>
</head>
<body>
    <h1>My Docker Image - Version 2</h1>
    <p>This website is running inside my own Docker container.</p>
    <p>Azure / DevOps Learning Roadmap</p>
</body>
</html>
```

The application served the expected Version 2 content.

This confirms that the published image could be retrieved and used to start a functioning container.

## 14. Inspecting Container Logs

Check the logs:

```bash
docker logs --tail 20 registry-nginx-test
```

The Nginx logs showed successful initialization and an HTTP request:

```text
"GET / HTTP/1.1" 200 286
```

Explanation:

- `GET /`: HTTP request for the website root.
- `200`: successful HTTP response.
- `286`: response body size in bytes.

The logs confirm that Nginx started and served the requested page.

In real deployments, logs are an important troubleshooting source.

## 15. Final Cleanup

Stop the test container:

```bash
docker stop registry-nginx-test
```

Remove it:

```bash
docker rm registry-nginx-test
```

Verify:

```bash
docker ps -a --filter name=registry-nginx-test
```

The command returned no matching containers.

Check that the image remains available:

```bash
docker image ls tomislav1989/devops-nginx
```

Observed result:

```text
tomislav1989/devops-nginx:v2   32bd9bf67c81
```

The test container was removed, but the image remained locally available.

The published image also remained available on Docker Hub.

This demonstrates the separation between:

- Containers
- Local images
- Registry-hosted images

## 16. How This Connects to CI/CD

A typical CI/CD workflow for a containerized application looks like this:

```text
Developer pushes code to GitHub
              |
              v
GitHub Actions workflow starts
              |
              v
Application tests run
              |
              v
Docker image is built
              |
              v
Image is tagged with a version or commit SHA
              |
              v
Image is pushed to a container registry
              |
              v
Deployment environment pulls the image
              |
              v
Application is deployed
```

In our future Azure/DevOps labs, we will extend this workflow with:

- GitHub Actions
- Azure Container Registry
- Automated image builds
- Secure registry authentication
- Deployment automation
- Kubernetes

The core principles remain the same regardless of the registry provider.

## 17. Key Takeaways

- A Docker registry stores and distributes container images.
- Docker Hub is Docker's default public registry.
- Docker image names include a repository and an optional explicit tag.
- `docker tag` creates another reference to an existing image.
- `docker login` authenticates the Docker CLI to a registry.
- `docker push` publishes an image to a registry.
- Registries can reuse existing image layers.
- A local Image ID and a registry digest identify different objects.
- Tags can change; digests identify specific published content.
- `docker pull` retrieves an image from a registry.
- Removing a local tag does not delete the registry-hosted image.
- Removing a container does not automatically delete its image.
- Image publishing is a fundamental step in CI/CD pipelines.

---

# Lesson 7 – Docker Multi-stage Builds, .dockerignore & Image Optimization

## 1. Lesson Objectives

This lesson demonstrates how to build smaller, more efficient Docker images by separating application compilation from the final runtime environment.

Topics covered:

- Docker build context
- Dockerfile instruction order
- Image names and tags
- Single-stage builds
- The `.dockerignore` file
- Multi-stage builds
- Go application compilation
- Image size optimization
- Docker image layers and history
- Runtime validation
- Container cleanup

The practical lab uses a small Go HTTP application.

The application is compiled inside Docker, so Go does not need to be installed on the host machine.

## 2. Lab Directory Structure

Project directory:

```text
docker/multistage-lab/
├── .dockerignore
├── Dockerfile.single
├── Dockerfile.multi
├── debug.log
├── go.mod
└── main.go
```

File responsibilities:

| File | Purpose |
|---|---|
| `main.go` | Go HTTP application source code |
| `go.mod` | Go module definition |
| `debug.log` | Demonstrates exclusion from the build context |
| `.dockerignore` | Defines files excluded from the Docker build context |
| `Dockerfile.single` | Single-stage image definition |
| `Dockerfile.multi` | Multi-stage image definition |

## 3. Docker Build Context

The build context is the collection of files available to Docker during an image build.

Example:

```bash
docker build -f Dockerfile.single -t devops-go:single .
```

Command breakdown:

| Argument | Meaning |
|---|---|
| `docker build` | Builds a Docker image |
| `-f Dockerfile.single` | Selects the Dockerfile |
| `-t devops-go:single` | Assigns the image name and tag |
| `.` | Uses the current directory as the build context |

The final dot is particularly important.

When executed from `docker/multistage-lab`, Docker uses that directory as the build context.

The build context is not the same as the final Docker image.

A file can be available during the build without necessarily being copied into the final image.

For example:

```dockerfile
COPY . .
```

copies all non-excluded files from the build context into the current working directory inside the image.

By contrast:

```dockerfile
COPY main.go .
```

copies only `main.go`.

The first dot in `COPY . .` identifies the source within the build context.

The second dot identifies the destination inside the image, relative to `WORKDIR`.

## 4. Go HTTP Application

File: `main.go`

```go
package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintln(w, "Hello from Docker Multi-stage Build Lab!")
    })

    log.Println("Server listening on port 8080")

    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

Explanation:

- `package main` defines an executable Go program.
- `net/http` provides HTTP server functionality.
- `http.HandleFunc("/")` registers a handler for the root URL.
- `fmt.Fprintln` writes the response to the HTTP client.
- `http.ListenAndServe(":8080", nil)` starts the HTTP server on port 8080.
- `log.Fatal` reports a server error and terminates the application.

Expected HTTP response:

```text
Hello from Docker Multi-stage Build Lab!
```

File: `go.mod`

```go
module example.com/devops/multistage-lab

go 1.23
```

The application uses only the Go standard library and requires no external Go dependencies.

## 5. Single-stage Dockerfile

File: `Dockerfile.single`

```dockerfile
FROM golang:1.23-alpine

WORKDIR /app

COPY . .

RUN go build -o server .

EXPOSE 8080

CMD ["./server"]
```

Instruction breakdown:

### FROM

```dockerfile
FROM golang:1.23-alpine
```

Selects the base image containing the Go compiler and supporting build environment.

### WORKDIR

```dockerfile
WORKDIR /app
```

Sets `/app` as the working directory for subsequent instructions.

If the directory does not exist, Docker creates it.

### COPY

```dockerfile
COPY . .
```

Copies the available build context files into `/app`.

Without `.dockerignore`, this also copies unnecessary files such as `debug.log`.

### RUN

```dockerfile
RUN go build -o server .
```

Compiles the Go application during image creation.

Command breakdown:

- `go build` compiles the Go application.
- `-o server` names the generated executable `server`.
- `.` selects the Go package in the current directory.

The generated executable is stored at `/app/server` inside the image.

It is not automatically created in the host's project directory.

### EXPOSE

```dockerfile
EXPOSE 8080
```

Documents that the application listens on port 8080.

`EXPOSE` does not automatically publish the port to the host.

Port publishing requires a command such as:

```bash
docker run -p 8082:8080 devops-go:single
```

### CMD

```dockerfile
CMD ["./server"]
```

Defines the default command executed when the container starts.

Because `WORKDIR` is `/app`, the command runs `/app/server`.

A command supplied after the image name in `docker run` overrides this default `CMD`.

Example:

```bash
docker run --rm devops-go:single ls -la /app
```

This executes `ls -la /app` instead of starting the HTTP server.

## 6. Dockerfile Instruction Order

Dockerfile instructions are processed sequentially.

Instruction order matters when later operations depend on earlier ones.

For this application, the logical order is:

```text
FROM
  |
WORKDIR
  |
COPY
  |
RUN
  |
EXPOSE
  |
CMD
```

For example, the source code must be copied before running `go build`.

Otherwise, the compiler will not find the application source files.

However, not every instruction has a fixed mandatory position.

For example, `EXPOSE 8080` could appear earlier without changing how the application is compiled.

Instruction order also affects Docker build caching.

Changes to an earlier instruction or its inputs can invalidate the cache for subsequent build steps.

Production Dockerfiles are often organized to maximize cache reuse.

## 7. Building the Single-stage Image

Build command:

```bash
cd ~/workspace/azure-learning-labs/docker/multistage-lab

docker build \
  -f Dockerfile.single \
  -t devops-go:single \
  .
```

Inspect the image:

```bash
docker image ls devops-go
```

Inspect files inside the image:

```bash
docker run --rm devops-go:single ls -la /app
```

Observed files:

```text
Dockerfile.single
debug.log
go.mod
main.go
server
```

The `server` file is the compiled executable.

The `debug.log` file is unnecessary for the application but was copied because of `COPY . .`.

Observed single-stage image size:

```text
327 MB
```

This image includes the Go compiler, build environment, source code and compiled application.

## 8. The .dockerignore File

The `.dockerignore` file excludes matching files from the Docker build context.

File: `.dockerignore`

```dockerignore
debug.log
.git
*.tmp
```

Rules:

| Pattern | Meaning |
|---|---|
| `debug.log` | Excludes the debug log |
| `.git` | Excludes Git metadata when present within the context |
| `*.tmp` | Excludes matching temporary files |

The `.dockerignore` file does not delete files from the host filesystem.

It only controls which files are available in the Docker build context.

It can improve build efficiency and help prevent unnecessary files from entering images.

However, `.dockerignore` is not a substitute for proper secrets management.

Passwords, access tokens and private keys should not be embedded in Docker images.

## 9. Building the Image with .dockerignore

Build a new image using the same single-stage Dockerfile:

```bash
docker build \
  -f Dockerfile.single \
  -t devops-go:ignored \
  .
```

Inspect the image:

```bash
docker run --rm devops-go:ignored ls -la /app
```

Observed files:

```text
.dockerignore
Dockerfile.single
go.mod
main.go
server
```

The `debug.log` file is no longer present.

This demonstrates that `.dockerignore` excluded the file before `COPY . .` was executed.

The `.dockerignore` file itself remained available in the context and was copied by `COPY . .`.

Compare the image sizes:

```bash
docker image ls devops-go
```

Observed results:

| Image | Size |
|---|---:|
| `devops-go:single` | 327 MB |
| `devops-go:ignored` | 327 MB |

Excluding a small text file did not significantly reduce image size.

The Go compiler and build environment were still present.

This motivates using a multi-stage build.

## 10. Multi-stage Builds

A multi-stage Dockerfile contains multiple `FROM` instructions.

Each `FROM` starts a new build stage.

The main purpose is to separate application compilation from the final runtime environment.

In this lab:

1. The builder stage compiles the Go application.
2. The runtime stage starts from a smaller Alpine image.
3. Only the compiled executable is copied into the final image.

The final image does not include the Go compiler or application source files.

## 11. Multi-stage Dockerfile

File: `Dockerfile.multi`

```dockerfile
# Stage 1 - Build the application
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod main.go ./

RUN CGO_ENABLED=0 go build -o server .

# Stage 2 - Run the application
FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/server ./server

EXPOSE 8080

CMD ["./server"]
```

### Builder stage

```dockerfile
FROM golang:1.23-alpine AS builder
```

Uses the Go base image and names the stage `builder`.

The stage name is referenced later when copying the compiled executable.

```dockerfile
COPY go.mod main.go ./
```

Copies only the files needed to build this application.

Unlike `COPY . .`, this does not copy unrelated project files.

```dockerfile
RUN CGO_ENABLED=0 go build -o server .
```

Compiles the Go application with CGO disabled.

For this simple application, this allows the executable to run without external C library dependencies.

### Runtime stage

```dockerfile
FROM alpine:3.21
```

Starts a new stage using a smaller Alpine Linux image.

The Go compiler is not included in this runtime base image.

```dockerfile
COPY --from=builder /app/server ./server
```

Copies the compiled executable from the builder stage into the runtime stage.

This is the key multi-stage instruction.

The source is `/app/server` inside the builder stage.

The destination is `./server`, relative to `/app` in the runtime stage.

The final image contains the compiled application and the Alpine runtime filesystem.

## 12. Building the Multi-stage Image

Build command:

```bash
docker build \
  -f Dockerfile.multi \
  -t devops-go:multi \
  .
```

Compare images:

```bash
docker image ls devops-go
```

Observed results:

| Image | Image ID | Size |
|---|---|---:|
| `devops-go:single` | `d87b92699efa` | 327 MB |
| `devops-go:ignored` | `2a068f33d297` | 327 MB |
| `devops-go:multi` | `ac833194a637` | 15.3 MB |

Inspect the runtime application directory:

```bash
docker run --rm devops-go:multi ls -la /app
```

Observed result:

```text
/app/
└── server
```

The final image does not contain:

- `main.go`
- `go.mod`
- `debug.log`
- `Dockerfile.single`
- Go compiler and build tools

Only the compiled application is present in `/app`.

The Alpine base image still provides its own runtime filesystem and utilities.

## 13. Image Size Optimization Results

The single-stage image was approximately:

```text
327 MB
```

The multi-stage image was approximately:

```text
15.3 MB
```

Approximate size reduction:

```text
327 MB - 15.3 MB = 311.7 MB
```

Percentage reduction:

```text
(327 - 15.3) / 327 * 100 = 95.3%
```

The multi-stage image is approximately 95.3% smaller.

Benefits of smaller images may include:

- Reduced image transfer times
- Lower storage requirements
- Faster image distribution
- Fewer unnecessary packages
- Reduced potential attack surface

A smaller image is not automatically secure.

Image security also depends on base image maintenance, dependency vulnerabilities, runtime permissions, secrets management and other controls.

## 14. Running and Testing the Multi-stage Application

Start the container:

```bash
docker run -d \
  --name devops-go-multi-test \
  -p 8082:8080 \
  devops-go:multi
```

Arguments:

| Argument | Meaning |
|---|---|
| `-d` | Runs the container in detached mode |
| `--name` | Assigns a container name |
| `-p 8082:8080` | Maps host port 8082 to container port 8080 |
| `devops-go:multi` | Selects the optimized image |

Check container status:

```bash
docker ps --filter name=devops-go-multi-test
```

Observed status:

```text
Up
```

Test the HTTP endpoint:

```bash
curl http://localhost:8082
```

Observed response:

```text
Hello from Docker Multi-stage Build Lab!
```

Check application logs:

```bash
docker logs devops-go-multi-test
```

Observed output:

```text
2026/11/20 09:51:15 Server listening on port 8080
```

This confirms that the application runs successfully in the final Alpine-based image without the Go compiler.

## 15. Understanding Docker Image Layers

Docker images are composed of filesystem layers and image metadata.

Instructions such as `COPY` and `RUN` can create filesystem layers.

Instructions such as `CMD`, `EXPOSE` and `WORKDIR` generally update metadata and may show a size of `0B` in image history.

Inspect the single-stage image:

```bash
docker history --human devops-go:single
```

Important observed history entries:

| History entry | Size |
|---|---:|
| Go base image layer | 237 MB |
| `RUN go build -o server .` | 80.5 MB |
| `COPY . .` | 564 B |
| Alpine base layer | 8.31 MB |

The Go build step added significantly more data than the final executable alone.

This can include compiler-generated intermediate build artifacts and caches.

Inspect the multi-stage image:

```bash
docker history --human devops-go:multi
```

Important observed history entries:

| History entry | Size |
|---|---:|
| Alpine base layer | 7.79 MB |
| `COPY /app/server ./server` | 7.46 MB |
| `WORKDIR /app` | 0 B |
| `EXPOSE 8080` | 0 B |
| `CMD ["./server"]` | 0 B |

The final image does not contain the Go builder stage layers.

The builder stage is used during compilation, but its filesystem is not included in the final runtime image.

The `<missing>` entries displayed by `docker history` are normal and do not mean that the image layers are missing or broken.

## 16. Container Cleanup

Stop the test container:

```bash
docker stop devops-go-multi-test
```

Remove the container:

```bash
docker rm devops-go-multi-test
```

Verify cleanup:

```bash
docker ps -a --filter name=devops-go-multi-test
```

Observed result:

```text
CONTAINER ID   IMAGE   COMMAND   CREATED   STATUS   PORTS   NAMES
```

No matching container remained.

The Docker images were retained for comparison.

The `--rm` option can also be used with `docker run` to automatically remove a container after it exits.

Example:

```bash
docker run --rm devops-go:multi ls -la /app
```

This removes the temporary container but does not delete the Docker image.

## 17. Production Considerations

The lab demonstrates important optimization techniques, but a production-ready Docker image requires additional considerations.

Recommended practices include:

- Use maintained and supported base images.
- Pin image versions or digests when reproducibility is important.
- Regularly rebuild images to receive security updates.
- Use `.dockerignore` to exclude unnecessary files.
- Copy only the files needed for each build stage.
- Separate build dependencies from runtime dependencies.
- Prefer running applications as a non-root user where practical.
- Avoid embedding secrets in Dockerfiles or image layers.
- Scan images for known vulnerabilities.
- Use automated image builds in CI/CD pipelines.
- Validate that the application runs correctly in the final runtime image.

The Go and Alpine image versions used in this lab are recorded for reproducibility of the exercise, not as a recommendation to use those exact versions indefinitely.

## 18. CI/CD Relevance

Multi-stage builds are especially useful in automated delivery pipelines.

A typical workflow is:

```text
Developer commits code
        |
        v
GitHub repository
        |
        v
CI pipeline
        |
        v
Docker multi-stage build
        |
        v
Optimized runtime image
        |
        v
Container registry
        |
        v
Deployment environment
```

The CI pipeline can build the application using a compiler image and publish only the optimized runtime image.

This keeps build tooling out of the deployed image.

The resulting image can be deployed to services such as Azure Container Apps, Azure Kubernetes Service or other container platforms.

## 19. Key Takeaways

- Docker build context defines which files are available during image construction.
- The final dot in `docker build ... .` selects the current directory as the build context.
- `COPY` controls which available files enter the image.
- Dockerfile instruction order matters when instructions depend on earlier steps.
- `-t` assigns a name and tag to an image.
- `go build -o server .` creates the compiled Go executable.
- `.dockerignore` excludes matching files from the build context.
- Excluding small files does not necessarily reduce image size significantly.
- Single-stage builds may retain unnecessary compilers and build artifacts.
- Multi-stage builds separate compilation from runtime execution.
- `COPY --from=builder` copies files from a previous build stage.
- The optimized image successfully ran the same Go HTTP application.
- The image size decreased from 327 MB to 15.3 MB.
- The measured reduction was approximately 95.3%.
- `docker history` helps inspect image construction and layer sizes.
- Smaller images can improve distribution efficiency and reduce unnecessary software.
- Multi-stage builds are an important building block for production CI/CD pipelines.

---

# Lesson 8 - Container Security & Best Practices

## 1. Lesson Overview

The objective of this lesson was to understand and implement practical
Docker container security mechanisms and combine them into a
production-oriented container configuration.

The lesson continued using the Go HTTP application created during
Lesson 7 - Multi-stage Builds & Image Optimization.

The existing application and Dockerfiles were preserved to demonstrate
the progressive development of container security.

### Learning Objectives

- Understand root and non-root container execution.
- Apply the principle of least privilege.
- Scan Docker images for known vulnerabilities.
- Remediate vulnerable operating system packages and application dependencies.
- Implement container health checks.
- Configure CPU and memory resource limits.
- Understand Linux cgroups and resource enforcement.
- Implement a read-only root filesystem.
- Configure temporary writable filesystems using tmpfs.
- Understand and restrict Linux capabilities.
- Prevent privilege escalation through executable files.
- Combine image-level and runtime-level security controls.
- Validate a production-oriented Docker Compose configuration.
- Test automatic container recovery.

### Working Directory

```bash
cd ~/workspace/azure-learning-labs/docker/multistage-lab
```

---

## 2. Lab 1 - Root vs Non-root Container Execution

### 2.1 Security Principle

By default, Docker containers may execute applications as the root user
unless a different user is specified.

The root user has UID 0.

Running an application as root increases the potential impact of a
security vulnerability.

Container root is not automatically equivalent to unrestricted host
root because Docker applies namespaces, capabilities and other
security mechanisms.

Nevertheless, applications should normally execute as non-root users
unless elevated privileges are explicitly required.

This follows the principle of least privilege.

### 2.2 Inspecting the Existing Image

```bash
docker run --rm devops-go:multi whoami
docker run --rm devops-go:multi id
```

Command explanation:

- `docker run`: creates and starts a container.
- `--rm`: automatically removes the container after execution.
- `devops-go:multi`: the existing multi-stage image.
- `whoami`: displays the current username.
- `id`: displays the user ID, group ID and group memberships.

Observed result:

```text
root
uid=0(root) gid=0(root)
```

The application image used root as its default runtime user.

### 2.3 Creating a Non-root Dockerfile

A new Dockerfile named `Dockerfile.secure` was created.

```dockerfile
# Stage 1 - Build the application
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod main.go ./

RUN CGO_ENABLED=0 go build -o server .

# Stage 2 - Run the application
FROM alpine:3.21

RUN addgroup -S -g 10001 appgroup && \
    adduser -S -D -H -u 10001 -G appgroup appuser

WORKDIR /app

COPY --from=builder /app/server ./server

USER appuser

EXPOSE 8080

CMD ["./server"]
```

### 2.4 User and Group Configuration

```dockerfile
RUN addgroup -S -g 10001 appgroup && \
    adduser -S -D -H -u 10001 -G appgroup appuser
```

Explanation:

- `addgroup`: creates a Linux group.
- `-S`: creates a system group or system user.
- `-g 10001`: assigns the group ID.
- `adduser`: creates a Linux user.
- `-D`: does not assign a password.
- `-H`: does not create a home directory.
- `-u 10001`: assigns the user ID.
- `-G appgroup`: assigns the user's primary group.
- `&&`: executes the second command only if the first succeeds.

UID and GID 10001 were selected explicitly for this application.

These numbers identify the user and group. They do not automatically
grant any special permissions.

### 2.5 USER Instruction

```dockerfile
USER appuser
```

The USER instruction defines the default user for subsequent RUN
instructions and for the application executed when a container starts.

The application binary remains owned by root.

This allows the non-root application user to execute the binary without
being able to modify it.

### 2.6 Building the Secure Image

```bash
docker build -f Dockerfile.secure -t devops-go:secure .
```

Explanation:

- `-f`: selects the Dockerfile.
- `-t`: assigns an image name and tag.
- `.`: uses the current directory as the build context.

### 2.7 Comparing Runtime Users

```bash
docker run --rm devops-go:multi whoami
docker run --rm devops-go:multi id

docker run --rm devops-go:secure whoami
docker run --rm devops-go:secure id
```

Observed results:

| Image | User | UID | GID |
|---|---|---:|---:|
| devops-go:multi | root | 0 | 0 |
| devops-go:secure | appuser | 10001 | 10001 |

### 2.8 Linux File Permissions

```bash
docker run --rm devops-go:secure ls -l /app/server
```

Observed permissions:

```text
-rwxr-xr-x    1 root root    7463260 /app/server
```

Permission structure:

```text
-  rwx  r-x  r-x
```

- First character: file type.
- First permission group: owner permissions.
- Second permission group: group permissions.
- Third permission group: other users' permissions.

Permission symbols:

- `r`: read.
- `w`: write.
- `x`: execute.
- `-`: permission not granted.

Numeric representation:

- Owner: 7 = read + write + execute.
- Group: 5 = read + execute.
- Others: 5 = read + execute.

The resulting permission mode is 755.

The appuser can read and execute the application binary but cannot
modify it under the tested permissions.

### 2.9 Testing Write Permissions

Root container:

```bash
docker run --rm devops-go:multi \
  sh -c 'touch /app/test.txt && ls -l /app/test.txt'
```

Result:

```text
-rw-r--r--    1 root root    0 /app/test.txt
```

Non-root container:

```bash
docker run --rm devops-go:secure \
  sh -c 'touch /app/test.txt && ls -l /app/test.txt'
```

Result:

```text
touch: /app/test.txt: Permission denied
```

The non-root application user could not create files in the
root-owned application directory.

### 2.10 Application Validation

```bash
docker run -d \
  --name devops-go-secure-test \
  -p 8083:8080 \
  devops-go:secure

docker ps --filter name=devops-go-secure-test

curl http://localhost:8083

docker exec devops-go-secure-test id

docker logs devops-go-secure-test
```

Observed HTTP response:

```text
Hello from Docker Multi-stage Build Lab!
```

The application successfully executed as UID 10001.

Cleanup:

```bash
docker stop devops-go-secure-test
docker rm devops-go-secure-test
```

---

## 3. Lab 2 - Docker Image Security Scanning

### 3.1 Vulnerability Scanning

A container image may contain vulnerabilities in:

- Operating system packages.
- Runtime libraries.
- Programming language dependencies.
- Compiled application components.

CVE stands for Common Vulnerabilities and Exposures.

A CVE identifier references a publicly documented vulnerability.

Vulnerability scanners compare detected software components and
versions against vulnerability databases.

Typical severity levels are:

- CRITICAL
- HIGH
- MEDIUM
- LOW
- UNKNOWN

A detected vulnerability does not automatically prove that the
application is exploitable.

Likewise, zero detected vulnerabilities does not guarantee complete
application security.

### 3.2 Installing Trivy

Trivy was installed on the Ubuntu host using its APT repository.

```bash
sudo apt-get install wget gnupg

wget -qO - https://aquasecurity.github.io/trivy-repo/deb/public.key \
  | gpg --dearmor \
  | sudo tee /usr/share/keyrings/trivy.gpg > /dev/null

echo "deb [signed-by=/usr/share/keyrings/trivy.gpg] https://aquasecurity.github.io/trivy-repo/deb generic main" \
  | sudo tee /etc/apt/sources.list.d/trivy.list

sudo apt-get update

sudo apt-get install trivy

trivy --version
```

Explanation:

- `wget`: downloads the repository signing key.
- `-q`: enables quiet output.
- `-O -`: writes the downloaded content to standard output.
- `gpg --dearmor`: converts the key to binary keyring format.
- `tee`: writes the content into the specified file.
- `signed-by`: associates the repository with its signing key.
- `apt-get update`: refreshes package repository metadata.
- `apt-get install`: installs the requested package.

Installed version:

```text
Version: 0.76.2
```

Trivy was installed on the host, not inside the application image.

### 3.3 Initial Security Scan

```bash
trivy image devops-go:secure
```

The initial scan detected:

| Component | Vulnerabilities |
|---|---:|
| Alpine Linux packages | 1 |
| Go standard library | 60 |
| Total | 61 |

Severity distribution:

| Severity | Findings |
|---|---:|
| CRITICAL | 1 |
| HIGH | 25 |
| MEDIUM | 32 |
| LOW | 3 |

The scanner also reported that the detected Alpine version was
unsupported, which could reduce vulnerability detection coverage.

### 3.4 Understanding Scan Results

Important vulnerability report fields:

- Library: affected software component.
- Vulnerability: CVE identifier.
- Severity: vulnerability severity classification.
- Status: remediation status.
- Installed Version: version detected inside the image.
- Fixed Version: version containing the available fix.
- Title: vulnerability description.

A status of `fixed` indicates that a fix is available.
It does not mean that the installed image has already been patched.

### 3.5 Filtering High and Critical Vulnerabilities

```bash
trivy image \
  --scanners vuln \
  --severity HIGH,CRITICAL \
  devops-go:secure
```

Explanation:

- `--scanners vuln`: enables vulnerability scanning.
- `--severity HIGH,CRITICAL`: displays only the selected severity levels.

Observed result:

```text
HIGH: 25
CRITICAL: 1
Total: 26
```

### 3.6 Updating Base Images

The original builder used Go 1.23 and the runtime used Alpine 3.21.

A new Dockerfile named `Dockerfile.patched` was created.

```dockerfile
# Stage 1 - Build the application
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

COPY go.mod main.go ./

RUN CGO_ENABLED=0 go build -o server .

# Stage 2 - Run the application
FROM alpine:3.24.4

RUN addgroup -S -g 10001 appgroup && \
    adduser -S -D -H -u 10001 -G appgroup appuser

WORKDIR /app

COPY --from=builder /app/server ./server

USER appuser

EXPOSE 8080

CMD ["./server"]
```

Updating the Go builder was necessary because the Go standard library
is compiled into the application binary.

Updating only the Alpine runtime would not remediate vulnerabilities
embedded in the compiled Go application.

Build command:

```bash
docker build --pull --no-cache \
  -f Dockerfile.patched \
  -t devops-go:patched .
```

- `--pull`: checks for updated content associated with the selected
  base image tags.
- `--no-cache`: prevents reuse of cached build layers.

### 3.7 Scanning the Patched Image

```bash
trivy image --scanners vuln devops-go:patched
```

Observed results:

| Component | Findings |
|---|---:|
| Alpine Linux packages | 11 |
| Go application binary | 0 |
| Total | 11 |

Severity distribution:

- MEDIUM: 7
- LOW: 4
- HIGH: 0
- CRITICAL: 0

The updated Go compiler eliminated all previously detected Go
vulnerabilities at the time of the scan.

Remaining findings were associated with Alpine packages, including
libcrypto3, libssl3 and zlib.

### 3.8 Checking Available Package Updates

```bash
docker run --rm --user root devops-go:patched \
  sh -c 'apk update && apk list --upgradable'
```

Explanation:

- `--user root`: temporarily overrides the default non-root user.
- `apk update`: refreshes Alpine repository metadata.
- `apk list --upgradable`: lists packages with available upgrades.

Available updates included:

| Package | Installed | Available |
|---|---|---|
| apk-tools | 3.0.9-r0 | 3.0.11-r0 |
| libapk | 3.0.9-r0 | 3.0.11-r0 |
| libcrypto3 | 3.5.9-r0 | 3.5.9-r2 |
| libssl3 | 3.5.9-r0 | 3.5.9-r2 |
| zlib | 1.3.2-r1 | 1.4-r0 |

This temporary container did not modify the original image.

### 3.9 Creating the Hardened Image

A new Dockerfile named `Dockerfile.hardened` was created.

The following instruction was added immediately after the runtime
FROM instruction:

```dockerfile
RUN apk upgrade --no-cache
```

This instruction upgrades installed Alpine packages during the image
build.

It is executed before switching to the non-root user because package
management requires elevated permissions.

Build:

```bash
docker build --pull --no-cache \
  -f Dockerfile.hardened \
  -t devops-go:hardened .
```

Scan:

```bash
trivy image --scanners vuln devops-go:hardened
```

Observed results:

| Component | Findings |
|---|---:|
| Alpine Linux packages | 0 |
| Go application binary | 0 |
| Total | 0 |

### 3.10 Verifying Installed Package Versions

```bash
docker run --rm devops-go:hardened \
  apk list --installed libcrypto3 libssl3 zlib apk-tools libapk
```

The installed package versions matched the available upgraded versions
identified during the previous test.

### 3.11 Functional Validation

```bash
docker run -d \
  --name devops-go-hardened-test \
  -p 8084:8080 \
  devops-go:hardened

docker ps --filter name=devops-go-hardened-test

curl http://localhost:8084

docker exec devops-go-hardened-test id

docker logs devops-go-hardened-test
```

The application returned the expected HTTP response and continued
running as the non-root user.

### 3.12 Security Gate Simulation

A security gate is an automated validation step that prevents a
pipeline from continuing when defined security requirements are not met.

The policy selected for this lab was to reject images containing HIGH
or CRITICAL vulnerability findings.

```bash
trivy image \
  --scanners vuln \
  --severity HIGH,CRITICAL \
  --exit-code 1 \
  devops-go:secure

echo $?
```

Observed exit code:

```text
1
```

The original image failed the security gate.

The hardened image was then tested:

```bash
trivy image \
  --scanners vuln \
  --severity HIGH,CRITICAL \
  --exit-code 1 \
  devops-go:hardened

echo $?
```

Observed exit code:

```text
0
```

Explanation:

- `--exit-code 1`: returns exit code 1 when matching findings exist.
- `$?`: contains the exit code of the immediately preceding command.
- Exit code 0: successful execution.
- Non-zero exit code: failure or another unsuccessful condition.

CI/CD systems can use these exit codes to prevent vulnerable images
from progressing to deployment.

The actual GitHub Actions integration will be covered in Lesson 10.

### 3.13 Security Scan Comparison

| Image | Detected vulnerabilities |
|---|---:|
| devops-go:secure | 61 |
| devops-go:patched | 11 |
| devops-go:hardened | 0 |

All initially detected findings were eliminated at the time of the
final scan.

Package upgrades and vulnerability databases change over time.
The results are therefore point-in-time observations.

Using `apk upgrade` against a changing package repository also
introduces a build reproducibility trade-off.

Cleanup:

```bash
docker stop devops-go-hardened-test
docker rm devops-go-hardened-test
```

---

## 4. Lab 3 - Docker HEALTHCHECK

### 4.1 Running vs Healthy

A running container does not necessarily mean that its application
is functioning correctly.

Docker HEALTHCHECK provides an additional mechanism for periodically
testing application functionality.

Possible health states:

- starting
- healthy
- unhealthy

A standalone Docker container is not automatically restarted solely
because its health status becomes unhealthy.

### 4.2 Inspecting the Existing Image

```bash
docker image inspect devops-go:hardened \
  --format '{{json .Config.Healthcheck}}'
```

Observed result:

```text
null
```

The image did not contain a health check.

### 4.3 Checking Health Check Dependencies

```bash
docker run --rm devops-go:hardened \
  sh -c 'command -v wget && wget --help'
```

The image already contained BusyBox wget at:

```text
/usr/bin/wget
```

The required quiet and spider options were available.

### 4.4 Adding HEALTHCHECK

A new Dockerfile named `Dockerfile.healthcheck` was created.

The following instruction was added:

```dockerfile
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q --spider http://127.0.0.1:8080/ || exit 1
```

Explanation:

- `--interval=10s`: runs the regular health check every 10 seconds.
- `--timeout=3s`: limits each check to three seconds.
- `--start-period=5s`: provides an initial startup grace period.
- `--retries=3`: marks the container unhealthy after three consecutive
  counted failures.
- `wget -q`: performs the request with quiet output.
- `--spider`: checks the URL without saving the response body.
- `127.0.0.1:8080`: accesses the application inside the container.
- `|| exit 1`: returns a failure exit code if wget fails.

Failures during the startup grace period are not counted unless
a successful check has already completed.

The health check runs in the container's environment using the
configured runtime user.

The health check CMD is separate from the main application CMD.

### 4.5 Building and Inspecting the Image

```bash
docker build \
  -f Dockerfile.healthcheck \
  -t devops-go:healthcheck .
```

```bash
docker image inspect devops-go:healthcheck \
  --format '{{json .Config.Healthcheck}}' \
  | python3 -m json.tool
```

Observed configuration:

```json
{
    "Test": [
        "CMD-SHELL",
        "wget -q --spider http://127.0.0.1:8080/ || exit 1"
    ],
    "Interval": 10000000000,
    "Timeout": 3000000000,
    "StartPeriod": 5000000000,
    "Retries": 3
}
```

Docker represents these durations internally in nanoseconds.

### 4.6 Testing a Healthy Container

```bash
docker run -d \
  --name devops-go-healthcheck-test \
  -p 127.0.0.1:8085:8080 \
  devops-go:healthcheck

docker ps --filter name=devops-go-healthcheck-test

docker inspect devops-go-healthcheck-test \
  --format '{{json .State.Health}}' \
  | python3 -m json.tool
```

Observed results:

- Container status: healthy.
- FailingStreak: 0.
- Health check exit code: 0.
- Regular checks approximately ten seconds apart.

### 4.7 Simulating an Unhealthy Container

The same image was started with an intentionally incorrect health
check port.

```bash
docker run -d \
  --name devops-go-unhealthy-test \
  -p 127.0.0.1:8086:8080 \
  --health-cmd='wget -q --spider http://127.0.0.1:9999/ || exit 1' \
  --health-interval=5s \
  --health-timeout=3s \
  --health-retries=3 \
  --health-start-period=0s \
  devops-go:healthcheck
```

Validation:

```bash
docker ps --filter name=devops-go-unhealthy-test

curl http://localhost:8086

docker inspect devops-go-unhealthy-test \
  --format '{{json .State.Health}}' \
  | python3 -m json.tool
```

Observed results:

```text
Status: unhealthy
FailingStreak: 16
ExitCode: 1
Connection refused
```

However, the application continued returning:

```text
Hello from Docker Multi-stage Build Lab!
```

The health check was incorrectly configured, while the application
itself remained functional.

This demonstrated that health checks must accurately represent
application health.

### 4.8 Docker vs Kubernetes Health Checks

Docker HEALTHCHECK is useful for standalone containers and Docker
Compose environments.

Kubernetes does not automatically use the Dockerfile HEALTHCHECK
instruction as its application probe configuration.

Kubernetes provides its own mechanisms:

- Liveness probe: detects when a container should be restarted.
- Readiness probe: determines whether a workload should receive traffic.
- Startup probe: allows applications additional initialization time.

These mechanisms will be covered during the Kubernetes and AKS phase.

Cleanup:

```bash
docker stop devops-go-healthcheck-test devops-go-unhealthy-test

docker rm devops-go-healthcheck-test devops-go-unhealthy-test

docker ps
```

---

## 5. Lab 4 - CPU and Memory Resource Limits

### 5.1 Resource Isolation

Without explicit resource limits, a container may consume a large
portion of the resources available to the Docker host.

Linux cgroups provide resource accounting and enforcement.

Docker uses cgroups to configure container resource restrictions.

Important Docker runtime options:

| Option | Purpose |
|---|---|
| --cpus | CPU usage limit |
| --memory | Memory limit |
| --memory-swap | Combined memory and swap limit |
| --cpu-shares | Relative CPU scheduling weight |
| --cpuset-cpus | Restricts execution to selected CPUs |

### 5.2 Inspecting Host Resources

```bash
docker info \
  --format 'CPUs: {{.NCPU}} | Total Memory: {{.MemTotal}} bytes'

nproc

free -h
```

Observed environment:

- Logical CPUs: 4.
- Available Docker host memory: approximately 5.788 GiB.
- Host swap: approximately 2 GiB.

### 5.3 Container Without Explicit Resource Limits

```bash
docker run -d \
  --name devops-go-unlimited \
  -p 127.0.0.1:8087:8080 \
  devops-go:healthcheck

docker stats --no-stream devops-go-unlimited
```

Initial memory observation:

```text
2.727 MiB / 5.788 GiB
```

The container had no explicit memory limit and was constrained by
the resources available to its environment.

### 5.4 Container With Resource Limits

```bash
docker run -d \
  --name devops-go-limited \
  --cpus=0.5 \
  --memory=128m \
  --memory-swap=128m \
  -p 127.0.0.1:8088:8080 \
  devops-go:healthcheck
```

Explanation:

- `--cpus=0.5`: allows CPU time equivalent to half of one logical CPU.
- `--memory=128m`: limits memory to 128 MiB.
- `--memory-swap=128m`: sets the combined memory and swap limit to
  the same value, preventing additional swap usage.

A CPU limit does not reserve a dedicated physical CPU.

A memory limit does not preallocate the specified amount of memory.

### 5.5 Comparing Resource Usage

```bash
docker stats --no-stream \
  devops-go-unlimited \
  devops-go-limited
```

Observed sample:

| Container | Memory usage | Memory limit |
|---|---:|---:|
| Unlimited | 3.641 MiB | 5.788 GiB |
| Limited | 1.750 MiB | 128 MiB |

The different observed memory usage values do not prove that setting
a memory limit automatically reduces application memory consumption.

### 5.6 Inspecting Docker Resource Configuration

```bash
docker inspect devops-go-unlimited \
  --format 'NanoCPUs={{.HostConfig.NanoCpus}} Memory={{.HostConfig.Memory}} MemorySwap={{.HostConfig.MemorySwap}}'

docker inspect devops-go-limited \
  --format 'NanoCPUs={{.HostConfig.NanoCpus}} Memory={{.HostConfig.Memory}} MemorySwap={{.HostConfig.MemorySwap}}'
```

Observed values:

| Parameter | Unlimited | Limited |
|---|---:|---:|
| NanoCPUs | 0 | 500000000 |
| Memory | 0 | 134217728 |
| MemorySwap | 0 | 134217728 |

One CPU corresponds to 1,000,000,000 NanoCPUs.

128 MiB corresponds to:

```text
128 x 1024 x 1024 = 134217728 bytes
```

Zero in these Docker configuration fields indicates that no explicit
limit was configured for the corresponding resource.

### 5.7 Controlled CPU Load Test

```bash
docker exec -d devops-go-unlimited \
  sh -c 'timeout 30 yes > /dev/null'

docker exec -d devops-go-limited \
  sh -c 'timeout 30 yes > /dev/null'

docker stats --no-stream \
  devops-go-unlimited \
  devops-go-limited
```

Explanation:

- `docker exec -d`: executes a command in the background.
- `yes`: continuously generates output.
- `> /dev/null`: discards the generated output.
- `timeout 30`: limits the test duration to 30 seconds.

Observed CPU usage:

| Container | CPU usage |
|---|---:|
| Unlimited | 96.40% |
| Limited | 48.60% |

In this Docker statistics output, approximately 100% corresponds to
one fully utilized logical CPU.

The limited container was throttled near its configured 0.5 CPU limit.

### 5.8 Inspecting the Cgroup Version

```bash
docker info \
  --format 'Cgroup Version: {{.CgroupVersion}} | Cgroup Driver: {{.CgroupDriver}}'
```

Observed result:

```text
Cgroup Version: 2 | Cgroup Driver: systemd
```

### 5.9 Inspecting CPU Limits in the Linux Kernel

```bash
docker exec devops-go-unlimited \
  cat /sys/fs/cgroup/cpu.max

docker exec devops-go-limited \
  cat /sys/fs/cgroup/cpu.max
```

Observed values:

```text
Unlimited: max 100000
Limited:   50000 100000
```

The first value represents the CPU quota.

The second value represents the scheduling period.

Both numeric values are expressed in microseconds.

The limited container can consume 50,000 microseconds of CPU time
during a 100,000 microsecond scheduling period.

```text
50000 / 100000 = 0.5 CPU
```

### 5.10 Inspecting CPU Throttling

```bash
docker exec devops-go-unlimited \
  cat /sys/fs/cgroup/cpu.stat

docker exec devops-go-limited \
  cat /sys/fs/cgroup/cpu.stat
```

Selected observed values:

| Parameter | Unlimited | Limited |
|---|---:|---:|
| usage_usec | 31405893 | 16956828 |
| nr_periods | 0 | 522 |
| nr_throttled | 0 | 300 |
| throttled_usec | 0 | 14484280 |

Explanation:

- `usage_usec`: cumulative CPU usage.
- `user_usec`: CPU time spent in user mode.
- `system_usec`: CPU time spent in kernel mode.
- `nr_periods`: number of recorded CPU bandwidth enforcement periods.
- `nr_throttled`: number of periods in which throttling occurred.
- `throttled_usec`: cumulative reported throttling duration.

Approximately 57.47% of the recorded periods for the limited
container experienced throttling.

This percentage does not represent the percentage of CPU performance
lost.

### 5.11 Inspecting Memory and Swap Limits

```bash
docker exec devops-go-unlimited \
  cat /sys/fs/cgroup/memory.max

docker exec devops-go-unlimited \
  cat /sys/fs/cgroup/memory.swap.max

docker exec devops-go-limited \
  cat /sys/fs/cgroup/memory.max

docker exec devops-go-limited \
  cat /sys/fs/cgroup/memory.swap.max
```

Observed results:

| Parameter | Unlimited | Limited |
|---|---|---|
| memory.max | max | 134217728 |
| memory.swap.max | max | 0 |

Docker's memory-swap configuration represents combined memory and
swap capacity.

The cgroups v2 memory.swap.max file represents the swap-only limit.

### 5.12 Controlled Out-of-Memory Test

A separate Python container was used to test memory enforcement.

```bash
docker run \
  --name devops-oom-test \
  --cpus=0.5 \
  --memory=64m \
  --memory-swap=64m \
  python:3.13-alpine \
  python -u -c 'print("Allocating 128 MiB of memory..."); data = bytearray(128 * 1024 * 1024); print("Allocation successful")'

echo $?
```

Python command explanation:

- `python -u`: disables output buffering.
- `-c`: executes the supplied Python code.
- `bytearray(...)`: allocates a writable byte array.
- `128 * 1024 * 1024`: requests 128 MiB of memory.

The container was limited to 64 MiB with no additional swap.

Observed result:

```text
Allocating 128 MiB of memory...
Exit code: 137
```

Exit code 137 is consistent with termination by SIGKILL:

```text
128 + 9 = 137
```

However, exit code 137 alone does not prove that an OOM event occurred.

### 5.13 Investigating the OOM Event

```bash
docker inspect devops-oom-test \
  --format '{{json .State}}' \
  | python3 -m json.tool
```

Observed state:

```text
Status: exited
ExitCode: 137
OOMKilled: false
```

The OOMKilled field unexpectedly reported false.

Additional investigation was required.

```bash
sudo dmesg -T \
  | grep -Ei 'oom|out of memory|killed process' \
  | tail -n 20
```

The Linux kernel reported a memory cgroup OOM event and termination
of the Python process.

Relevant kernel evidence included:

```text
constraint=CONSTRAINT_MEMCG
Memory cgroup out of memory: Killed process 22457 (python)
```

The kernel log also contained the Docker container's cgroup identifier.

```bash
docker inspect devops-oom-test --format '{{.Id}}'
```

The container ID matched the cgroup identifier in the kernel log.

Conclusion:

The Linux kernel confirmed that the Python process was terminated
because its memory cgroup limit was exceeded.

The reason Docker reported OOMKilled=false was not established
during this lab.

This demonstrated the importance of correlating Docker metadata with
Linux kernel evidence instead of relying on a single diagnostic field.

Cleanup:

```bash
docker stop devops-go-unlimited devops-go-limited

docker rm devops-go-unlimited devops-go-limited devops-oom-test

docker ps -a
```

---

## 6. Lab 5 - Read-only Filesystem

### 6.1 Filesystem Security

Docker normally provides a writable container layer.

A read-only root filesystem prevents applications from modifying
files in that filesystem.

This reduces the ability of a compromised application to modify
application binaries, configuration files and system files.

A read-only root filesystem does not automatically make separate
mounted filesystems read-only.

### 6.2 Testing the Default Writable Filesystem

```bash
docker run --rm devops-go:healthcheck \
  sh -c 'id && touch /tmp/test.txt && ls -l /tmp/test.txt'
```

Observed result:

```text
-rw-r--r--    1 appuser appgroup    0 /tmp/test.txt
```

The non-root user could create files in /tmp.

### 6.3 Enabling a Read-only Root Filesystem

```bash
docker run --rm --read-only devops-go:healthcheck \
  sh -c 'id && touch /tmp/test.txt && ls -l /tmp/test.txt'
```

Observed result:

```text
touch: /tmp/test.txt: Read-only file system
```

### 6.4 Testing Read-only Restrictions as Root

```bash
docker run --rm \
  --read-only \
  --user root \
  devops-go:healthcheck \
  sh -c 'id && touch /tmp/test.txt && ls -l /tmp/test.txt'
```

Observed result:

```text
touch: /tmp/test.txt: Read-only file system
```

The root user was also prevented from writing to the read-only
filesystem under the tested configuration.

The two relevant error types are:

- Permission denied: an operation is blocked by access permissions.
- Read-only file system: the filesystem does not permit writes.

### 6.5 Testing Application Functionality

```bash
docker run -d \
  --name devops-go-readonly \
  --read-only \
  -p 127.0.0.1:8089:8080 \
  devops-go:healthcheck

docker ps --filter name=devops-go-readonly

curl http://localhost:8089

docker logs devops-go-readonly

docker inspect devops-go-readonly \
  --format 'ReadonlyRootfs={{.HostConfig.ReadonlyRootfs}}'
```

Observed results:

```text
ReadonlyRootfs=true
Hello from Docker Multi-stage Build Lab!
```

The application also reached healthy status.

The Go application did not require a writable root filesystem.

### 6.6 Configuring tmpfs

Some applications require temporary writable storage.

A tmpfs mount provides a separate temporary, memory-backed filesystem.

Depending on host configuration, tmpfs data may also use swap.

```bash
docker run --rm \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=16m \
  devops-go:healthcheck \
  sh -c 'id && touch /tmp/test.txt && ls -l /tmp/test.txt'
```

Observed result:

```text
-rw-r--r--    1 appuser appgroup    0 /tmp/test.txt
```

Mount option explanation:

| Option | Purpose |
|---|---|
| rw | Allows reading and writing |
| noexec | Prevents direct execution of files |
| nosuid | Disables set-user-ID and set-group-ID effects |
| size=16m | Limits the filesystem to 16 MiB |

The root filesystem remained read-only.

Only the separately configured tmpfs mount provided the required
temporary writable location for this application.

### 6.7 Inspecting the tmpfs Mount

```bash
docker run --rm \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=16m \
  devops-go:healthcheck \
  sh -c 'mount | grep " on /tmp " && df -h /tmp'
```

Observed mount:

```text
tmpfs on /tmp type tmpfs (rw,nosuid,nodev,noexec,relatime,size=16384k)
```

Observed capacity:

```text
16.0M
```

Additional mount options:

- `nodev`: prevents interpretation of device special files.
- `relatime`: updates access timestamps according to relative
  timestamp rules.

The 16 MiB value is a maximum capacity, not a preallocated memory
reservation.

### 6.8 Testing noexec

```bash
docker run --rm \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=16m \
  devops-go:healthcheck \
  sh -c 'printf "#!/bin/sh\necho Hello\n" > /tmp/test.sh && chmod +x /tmp/test.sh && ls -l /tmp/test.sh && /tmp/test.sh'
```

Observed result:

```text
-rwxr-xr-x    1 appuser appgroup    21 /tmp/test.sh
sh: /tmp/test.sh: Permission denied
```

The file could be created and marked executable.

However, direct execution was blocked by the noexec mount option.

The noexec option does not necessarily prevent an interpreter from
reading a script as input.

### 6.9 Testing tmpfs Persistence

```bash
docker run -d \
  --name devops-go-tmpfs-test \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=16m \
  devops-go:healthcheck

docker exec devops-go-tmpfs-test \
  sh -c 'echo "Temporary data" > /tmp/test.txt'

docker exec devops-go-tmpfs-test ls -l /tmp/test.txt

docker exec devops-go-tmpfs-test cat /tmp/test.txt
```

Observed content:

```text
Temporary data
```

The container was stopped and started again:

```bash
docker stop devops-go-tmpfs-test

docker start devops-go-tmpfs-test

docker exec devops-go-tmpfs-test ls -la /tmp

docker exec devops-go-tmpfs-test cat /tmp/test.txt
```

Observed result:

```text
cat: can't open '/tmp/test.txt': No such file or directory
```

The tmpfs content was lost after the container stopped.

The same container received a new temporary filesystem when restarted.

### 6.10 Storage Comparison

| Storage type | Main purpose | Survives container stop/start |
|---|---|---|
| Writable container layer | Container-local changes | Yes |
| Docker volume | Persistent application data | Yes |
| tmpfs | Temporary data | No |

A writable container layer is removed when its container is removed.

A Docker volume can survive container removal unless explicitly deleted.

Cleanup:

```bash
docker stop devops-go-readonly devops-go-tmpfs-test

docker rm devops-go-readonly devops-go-tmpfs-test

docker ps -a
```

---

## 7. Lab 6 - Linux Capabilities and Privileges

### 7.1 Understanding Linux Capabilities

Linux capabilities divide traditional root privileges into separate
privileged operations.

Instead of granting every administrative privilege, a process can
receive only the specific privileges required for its operation.

A user ID identifies the user executing a process.

Capabilities determine which additional privileged operations that
process may perform.

These are separate security concepts.

### 7.2 Important Capabilities

| Capability | Purpose |
|---|---|
| CAP_CHOWN | Change file ownership |
| CAP_NET_ADMIN | Perform network administration |
| CAP_NET_BIND_SERVICE | Bind to privileged network ports where required |
| CAP_NET_RAW | Use raw and packet sockets |
| CAP_SYS_ADMIN | Perform a broad range of administrative operations |
| CAP_SYS_TIME | Modify system time |
| CAP_DAC_OVERRIDE | Bypass standard discretionary file permissions |

CAP_SYS_ADMIN is particularly security-sensitive because it covers
a broad range of administrative operations.

### 7.3 Inspecting Root and Non-root Capabilities

```bash
echo "===== ROOT ====="

docker run --rm --user root devops-go:healthcheck \
  sh -c 'id && grep "^Cap" /proc/self/status'

echo "===== NON-ROOT ====="

docker run --rm devops-go:healthcheck \
  sh -c 'id && grep "^Cap" /proc/self/status'
```

The grep command reads capability information from its own process
status in this test.

Observed capability masks:

| Field | Root | Appuser |
|---|---|---|
| CapInh | 0 | 0 |
| CapPrm | a80425fb | 0 |
| CapEff | a80425fb | 0 |
| CapBnd | a80425fb | a80425fb |
| CapAmb | 0 | 0 |

Leading zeros were omitted from this comparison table.

Capability field explanation:

- CapInh: inheritable capability set.
- CapPrm: permitted capability set.
- CapEff: currently effective capability set.
- CapBnd: capability bounding set, which restricts capability
  acquisition through applicable execution rules.
- CapAmb: ambient capability set.

The capability values are hexadecimal bitmasks.

Each capability corresponds to a particular bit.

### 7.4 Decoding Capability Masks

The Ubuntu host already contained the capsh utility.

```bash
command -v capsh
```

Observed result:

```text
/usr/sbin/capsh
```

Decode command:

```bash
capsh --decode=00000000a80425fb
```

The root process had 14 default capabilities in the tested Docker
configuration.

| Capability | Purpose |
|---|---|
| CAP_CHOWN | Change file ownership |
| CAP_DAC_OVERRIDE | Bypass discretionary file access checks |
| CAP_FOWNER | Bypass certain file ownership restrictions |
| CAP_FSETID | Preserve certain SUID and SGID bits |
| CAP_KILL | Bypass certain signal permission checks |
| CAP_SETGID | Change group identity |
| CAP_SETUID | Change user identity |
| CAP_SETPCAP | Manage certain process capability settings |
| CAP_NET_BIND_SERVICE | Bind privileged ports where required |
| CAP_NET_RAW | Use raw and packet sockets |
| CAP_SYS_CHROOT | Change a process root directory |
| CAP_MKNOD | Create special device files, subject to other restrictions |
| CAP_AUDIT_WRITE | Write to the kernel audit log |
| CAP_SETFCAP | Set file capabilities |

The default capability set did not include CAP_SYS_ADMIN,
CAP_NET_ADMIN or CAP_SYS_TIME.

### 7.5 Dropping All Capabilities

```bash
docker run --rm \
  --user root \
  --cap-drop=ALL \
  devops-go:healthcheck \
  sh -c 'id && grep "^Cap" /proc/self/status'
```

Observed result:

```text
uid=0(root) gid=0(root)
CapInh: 0000000000000000
CapPrm: 0000000000000000
CapEff: 0000000000000000
CapBnd: 0000000000000000
CapAmb: 0000000000000000
```

The process remained root but had no capabilities.

It retained ordinary permissions associated with its user identity
and file ownership.

This does not make root equivalent to a non-root user.

### 7.6 Selectively Adding a Capability

```bash
docker run --rm \
  --user root \
  --cap-drop=ALL \
  --cap-add=CHOWN \
  devops-go:healthcheck \
  sh -c 'id && grep "^Cap" /proc/self/status'
```

Observed result:

```text
CapInh: 0000000000000000
CapPrm: 0000000000000001
CapEff: 0000000000000001
CapBnd: 0000000000000001
CapAmb: 0000000000000000
```

Only CAP_CHOWN was restored.

### 7.7 Testing File Ownership Without CAP_CHOWN

```bash
docker run --rm \
  --user root \
  --cap-drop=ALL \
  devops-go:healthcheck \
  sh -c 'touch /tmp/test.txt && ls -l /tmp/test.txt && chown 10001:10001 /tmp/test.txt'
```

Observed result:

```text
-rw-r--r--    1 root root    0 /tmp/test.txt
chown: /tmp/test.txt: Operation not permitted
```

The root process could create the file but could not transfer
ownership to another user.

### 7.8 Testing File Ownership With CAP_CHOWN

```bash
docker run --rm \
  --user root \
  --cap-drop=ALL \
  --cap-add=CHOWN \
  devops-go:healthcheck \
  sh -c 'touch /tmp/test.txt && ls -l /tmp/test.txt && chown 10001:10001 /tmp/test.txt && ls -l /tmp/test.txt'
```

Observed result:

```text
-rw-r--r--    1 root root          0 /tmp/test.txt
-rw-r--r--    1 appuser appgroup   0 /tmp/test.txt
```

The ownership change succeeded after restoring only the required
capability.

This demonstrated the principle of least privilege.

### 7.9 No New Privileges

The no-new-privileges security setting prevents a process and its
descendants from gaining additional privileges through execution
of another program.

Examples include privilege gains associated with SUID executables
and file capabilities.

Baseline test:

```bash
docker run --rm devops-go:healthcheck \
  sh -c 'id && grep "^NoNewPrivs" /proc/self/status'
```

Observed result:

```text
NoNewPrivs: 0
```

Protected test:

```bash
docker run --rm \
  --security-opt=no-new-privileges:true \
  devops-go:healthcheck \
  sh -c 'id && grep "^NoNewPrivs" /proc/self/status'
```

Observed result:

```text
NoNewPrivs: 1
```

The security setting was successfully enabled.

A value of zero does not mean that the process can automatically
become root.

It means this additional restriction is not enabled.

### 7.10 Privileged Containers

The Docker privileged mode grants all capabilities, provides broad
device access and relaxes several container security restrictions.

Privileged containers should be avoided unless there is a specific
and justified technical requirement.

Privileged mode was discussed but intentionally not enabled during
this lab.

### 7.11 Final Capability Validation

```bash
docker run -d \
  --name devops-go-capabilities-test \
  --cap-drop=ALL \
  --security-opt=no-new-privileges:true \
  -p 127.0.0.1:8090:8080 \
  devops-go:healthcheck
```

Validation:

```bash
docker ps --filter name=devops-go-capabilities-test

curl http://localhost:8090

docker exec devops-go-capabilities-test \
  sh -c 'id && grep -E "^(Cap|NoNewPrivs)" /proc/1/status'
```

Unlike the earlier /proc/self/status tests, /proc/1/status provides
information about the main container process.

Observed results:

```text
uid=10001(appuser) gid=10001(appgroup)
CapInh: 0000000000000000
CapPrm: 0000000000000000
CapEff: 0000000000000000
CapBnd: 0000000000000000
CapAmb: 0000000000000000
NoNewPrivs: 1
```

The container was healthy and returned the expected HTTP response.

The application required no Linux capabilities.

Cleanup:

```bash
docker stop devops-go-capabilities-test

docker rm devops-go-capabilities-test

docker ps
```

---

## 8. Lab 7 - Production-oriented Container Configuration

### 8.1 Image Security vs Runtime Security

Not every security control belongs inside a Dockerfile.

| Security mechanism | Configuration location |
|---|---|
| Multi-stage build | Dockerfile |
| Base image selection | Dockerfile |
| Package upgrades | Dockerfile |
| Default non-root user | Dockerfile |
| HEALTHCHECK | Dockerfile |
| CPU limit | Runtime |
| Memory limit | Runtime |
| Swap restriction | Runtime |
| Read-only root filesystem | Runtime |
| tmpfs | Runtime |
| Capability restrictions | Runtime |
| No New Privileges | Runtime |
| Restart policy | Runtime |
| Vulnerability scanning | External validation or CI/CD |

The Dockerfile defines the image and its default execution settings.

Docker Compose defines how the container is deployed and executed.

### 8.2 Final Production Dockerfile

File: `docker/multistage-lab/Dockerfile.production`

```dockerfile
# Stage 1 - Build the application
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

COPY go.mod main.go ./

RUN CGO_ENABLED=0 go build -trimpath -o server .

# Stage 2 - Production runtime
FROM alpine:3.24.4

RUN apk upgrade --no-cache

RUN addgroup -S -g 10001 appgroup && \
    adduser -S -D -H -u 10001 -G appgroup appuser

WORKDIR /app

COPY --from=builder /app/server ./server

USER 10001:10001

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q --spider http://127.0.0.1:8080/ || exit 1

CMD ["./server"]
```

### 8.3 Dockerfile Improvements

The production Dockerfile introduced two functional changes compared
with Dockerfile.healthcheck.

First:

```dockerfile
RUN CGO_ENABLED=0 go build -trimpath -o server .
```

The `-trimpath` option removes local filesystem paths from the
compiled executable.

This reduces exposure of build environment paths and improves
build reproducibility.

Second:

```dockerfile
USER 10001:10001
```

The user and group are explicitly configured using numeric IDs.

The first value is the UID.

The second value is the GID.

Numeric user IDs are useful when validating non-root execution in
container orchestration environments.

The numeric IDs do not independently grant permissions.

### 8.4 Comparing Dockerfiles

```bash
cat Dockerfile.production

diff -u Dockerfile.healthcheck Dockerfile.production
```

The diff command confirmed the two functional changes and the
updated stage comment.

All previous security controls were preserved.

### 8.5 Building the Production Image

```bash
docker build --pull --no-cache \
  -f Dockerfile.production \
  -t devops-go:production .
```

Image verification:

```bash
docker image ls devops-go
```

Observed image inventory:

| Image | Reported disk usage |
|---|---:|
| devops-go:single | 327 MB |
| devops-go:ignored | 327 MB |
| devops-go:multi | 15.3 MB |
| devops-go:secure | 15.3 MB |
| devops-go:patched | 17.1 MB |
| devops-go:hardened | 23.7 MB |
| devops-go:healthcheck | 23.7 MB |
| devops-go:production | 24.5 MB |

Production image ID:

```text
2784a6d29380
```

The production image remained substantially smaller than the original
single-stage image.

The image disk usage values should not be added together to calculate
total storage consumption because Docker images may share layers.

### 8.6 Final Vulnerability Scan

```bash
trivy image --scanners vuln devops-go:production
```

Scan date: December 2, 2026.

Trivy updated its vulnerability database before scanning.

Observed database download size: 140.66 MiB.

Observed results:

| Target | Findings |
|---|---:|
| Alpine Linux 3.24.4 | 0 |
| app/server Go binary | 0 |
| Total | 0 |

The scanner also reported that Trivy version 0.77.0 was available.

The installed version remained 0.76.2.

The version notification did not indicate a scan failure.

### 8.7 Docker Compose Version

```bash
docker compose version
```

Observed result:

```text
Docker Compose version 2.40.3+ds1-0ubuntu1~22.04.1
```

### 8.8 Production Docker Compose Configuration

File: `docker/multistage-lab/compose.production.yaml`

```yaml
services:
  app:
    image: devops-go:production
    container_name: devops-go-production

    ports:
      - "127.0.0.1:8091:8080"

    cpus: 0.5
    mem_limit: 128m
    memswap_limit: 128m

    read_only: true

    tmpfs:
      - /tmp:rw,noexec,nosuid,size=16m

    cap_drop:
      - ALL

    security_opt:
      - no-new-privileges:true

    restart: unless-stopped
```

### 8.9 Compose Configuration Explanation

| Setting | Purpose |
|---|---|
| services | Defines application services |
| app | Service name |
| image | Selects the application image |
| container_name | Assigns a container name |
| ports | Configures host-to-container port mapping |
| cpus | Limits CPU usage |
| mem_limit | Limits memory usage |
| memswap_limit | Limits combined memory and swap |
| read_only | Makes the root filesystem read-only |
| tmpfs | Provides temporary writable storage |
| cap_drop | Removes Linux capabilities |
| security_opt | Configures additional security restrictions |
| restart | Configures automatic container recovery |

The application port was published only on the host loopback
interface.

```text
127.0.0.1:8091 -> container port 8080
```

This limits direct access through the published port to the local
host under the tested Docker configuration.

The application does not require public network exposure for this lab.

### 8.10 Restart Policies

| Policy | Behavior |
|---|---|
| no | No automatic restart |
| on-failure | Restart following a non-zero process exit |
| always | Restart automatically, including after daemon restart |
| unless-stopped | Restart automatically unless intentionally stopped |

An unhealthy health status alone does not trigger a restart under
these standalone Docker restart policies.

### 8.11 Validating Compose Configuration

```bash
docker compose -f compose.production.yaml config
```

The command validates and displays the normalized Compose configuration.

It does not start containers.

Observed normalized values:

```text
Project name: multistage-lab
Memory limit: 134217728
Memory and swap limit: 134217728
Default network: multistage-lab_default
```

Docker Compose automatically configured a default project network.

### 8.12 Starting the Production Container

```bash
docker compose -f compose.production.yaml up -d

docker compose -f compose.production.yaml ps

curl http://localhost:8091
```

Observed result:

```text
devops-go-production
devops-go:production
Up (healthy)
127.0.0.1:8091->8080/tcp
```

HTTP response:

```text
Hello from Docker Multi-stage Build Lab!
```

### 8.13 Inspecting Runtime Configuration

```bash
docker inspect devops-go-production \
  --format '{{json .HostConfig}}' \
  | python3 -m json.tool
```

Explanation:

- `docker inspect`: retrieves container metadata.
- `--format`: selects the requested information.
- `.HostConfig`: contains host-side container configuration.
- `json`: serializes the selected information.
- `|`: passes command output to the next command.
- `python3 -m json.tool`: formats JSON for readability.

Observed configuration:

| Parameter | Value |
|---|---|
| NanoCpus | 500000000 |
| Memory | 134217728 |
| MemorySwap | 134217728 |
| ReadonlyRootfs | true |
| CapDrop | ALL |
| CapAdd | null |
| SecurityOpt | no-new-privileges:true |
| Tmpfs | /tmp:rw,noexec,nosuid,size=16m |
| RestartPolicy | unless-stopped |
| Privileged | false |
| HostIp | 127.0.0.1 |
| HostPort | 8091 |

All inspected values matched the intended Compose configuration.

### 8.14 Validating the Main Application Process

```bash
docker exec devops-go-production \
  sh -c 'id && grep -E "^(Uid|Gid|Cap|NoNewPrivs)" /proc/1/status'
```

Observed result:

```text
uid=10001(appuser) gid=10001(appgroup) groups=10001(appgroup)
Uid:    10001   10001   10001   10001
Gid:    10001   10001   10001   10001
CapInh: 0000000000000000
CapPrm: 0000000000000000
CapEff: 0000000000000000
CapBnd: 0000000000000000
CapAmb: 0000000000000000
NoNewPrivs: 1
```

The four UID and GID values represent the real, effective, saved
and filesystem identities.

All identities matched the intended non-root configuration.

The main application process had no capabilities and the
no-new-privileges restriction was active.

### 8.15 Validating Filesystem Restrictions

```bash
docker exec devops-go-production touch /app/test.txt
```

Observed result:

```text
touch: /app/test.txt: Read-only file system
```

Testing temporary writable storage:

```bash
docker exec devops-go-production \
  sh -c 'touch /tmp/test.txt && ls -l /tmp/test.txt'
```

Observed result:

```text
-rw-r--r--    1 appuser appgroup    0 /tmp/test.txt
```

The root filesystem remained read-only while the separately mounted
tmpfs allowed temporary file creation.

### 8.16 Validating Kernel Resource Limits

```bash
docker exec devops-go-production \
  cat /sys/fs/cgroup/cpu.max

docker exec devops-go-production \
  cat /sys/fs/cgroup/memory.max

docker exec devops-go-production \
  cat /sys/fs/cgroup/memory.swap.max
```

Observed results:

```text
50000 100000
134217728
0
```

The Linux kernel enforced the intended CPU, memory and swap limits.

Configuration flow:

```text
Docker Compose
      |
      v
Docker Engine
      |
      v
Linux kernel / cgroups
```

### 8.17 Inspecting Resource Consumption

```bash
docker stats --no-stream devops-go-production
```

Observed sample:

| Metric | Value |
|---|---|
| CPU usage | 0.00% |
| Memory usage | 4.324 MiB |
| Memory limit | 128 MiB |
| Memory utilization | 3.38% |
| Network input | 14 kB |
| Network output | 6.07 kB |
| Block read | 11.6 MB |
| Block write | 0 B |
| PIDs | 5 |

The PIDs metric includes processes and threads.

These values represent a point-in-time observation of a mostly idle
application, not a production load test.

### 8.18 Testing Automatic Container Recovery

Initial restart count:

```bash
docker inspect devops-go-production \
  --format 'RestartCount={{.RestartCount}}'
```

Observed result:

```text
RestartCount=0
```

An unexpected application termination was simulated by sending
SIGKILL to the container's main process from the Ubuntu host.

The command used during the lab was:

```bash
sudo kill -9 "$(docker inspect --format '{{.State.Pid}}' devops-go-production)"
```

This is a destructive process-termination command and must not be
executed against an unverified process or a production workload
without authorization.

A safer approach for reproducing this controlled lab is to first
retrieve and validate the PID:

```bash
pid=$(docker inspect --format '{{.State.Pid}}' devops-go-production)

if [[ "$pid" =~ ^[0-9]+$ ]] && [ "$pid" -gt 1 ]; then
    ps -p "$pid" -o pid,user,args
else
    echo "Invalid container PID; aborting test."
fi
```

The process identity must be verified immediately before sending
any termination signal. PID reuse remains a possible race condition.

The original lab used the host-side process termination to simulate
an unexpected application failure rather than an intentional
`docker stop` operation.

Recovery validation:

```bash
docker ps --filter name=devops-go-production

docker inspect devops-go-production \
  --format 'RestartCount={{.RestartCount}}'

curl http://localhost:8091
```

Observed results:

```text
Container ID: a3ee35d657f6
Created: 51 minutes ago
Status: Up 6 seconds (healthy)
RestartCount=1
Hello from Docker Multi-stage Build Lab!
```

The container ID remained unchanged.

Docker restarted the existing container instead of creating a new one.

The application recovered and returned the expected HTTP response.

### 8.19 Final Validation Summary

| Security or reliability control | Result |
|---|---|
| Multi-stage build | Implemented |
| Updated Go builder | Implemented |
| Updated Alpine runtime | Implemented |
| Updated system packages | Implemented |
| Vulnerability scan | Zero findings at scan time |
| Non-root application process | Verified |
| Numeric UID and GID | Verified |
| Health check | Verified |
| CPU limit | Verified |
| Memory limit | Verified |
| Additional swap disabled | Verified |
| Read-only root filesystem | Verified |
| Temporary writable filesystem | Verified |
| All capabilities removed | Verified |
| No New Privileges | Verified |
| Privileged mode disabled | Verified |
| Local port binding | Verified |
| Automatic restart | Verified |
| Application HTTP functionality | Verified |

### 8.20 Cleanup

```bash
docker compose -f compose.production.yaml down

docker ps -a
```

The down command removes the Compose-managed container and project
network.

Application images and source configuration files are retained.

---

## 9. Final Architecture

```text
Go application source
        |
        v
Go builder image
        |
        | Compile application
        v
Alpine runtime image
        |
        | Updated packages
        | Non-root user
        | Health check
        v
Production Docker image
        |
        v
Trivy vulnerability scan
        |
        v
Docker Compose deployment
        |
        | CPU and memory limits
        | Read-only root filesystem
        | Temporary writable storage
        | Capability restrictions
        | No New Privileges
        | Restart policy
        v
Hardened running container
        |
        v
Runtime validation
```

---

## 10. Files Created During Lesson 8

```text
docker/
└── multistage-lab/
    ├── Dockerfile.single
    ├── Dockerfile.multi
    ├── Dockerfile.secure
    ├── Dockerfile.patched
    ├── Dockerfile.hardened
    ├── Dockerfile.healthcheck
    ├── Dockerfile.production
    ├── compose.production.yaml
    ├── .dockerignore
    ├── go.mod
    └── main.go
```

The original single-stage and multi-stage Dockerfiles were retained
from Lesson 7.

The additional Dockerfiles document the progressive implementation
of security improvements.

---

## 11. Final Image Comparison

| Image | Purpose | Reported disk usage |
|---|---|---:|
| devops-go:single | Original single-stage build | 327 MB |
| devops-go:ignored | Build context optimization | 327 MB |
| devops-go:multi | Multi-stage optimization | 15.3 MB |
| devops-go:secure | Non-root execution | 15.3 MB |
| devops-go:patched | Updated base images | 17.1 MB |
| devops-go:hardened | Updated runtime packages | 23.7 MB |
| devops-go:healthcheck | Application health monitoring | 23.7 MB |
| devops-go:production | Final production-oriented image | 24.5 MB |

The final production image was approximately 92.5% smaller than the
original single-stage image based on the reported disk usage values.

---

## 12. Production Considerations

The final configuration demonstrates practical security controls
for this specific application.

It is not a universal production security standard.

Real production deployments may additionally require:

- Image digest pinning and controlled dependency updates.
- Software Bill of Materials generation.
- Image signing and provenance verification.
- Automated vulnerability scanning in CI/CD.
- Secret management.
- Network segmentation and access control.
- TLS termination.
- Centralized logging and monitoring.
- Log rotation.
- Process count limits.
- Application-specific resource sizing and load testing.
- Backup and disaster recovery planning.
- Additional seccomp and mandatory access control policies.
- Regular image rebuilding and security patch management.

These controls must be selected according to application requirements,
organizational policies and the deployment environment.

---

## 13. Key Takeaways

Container security requires multiple independent layers of protection.

Running as a non-root user reduces unnecessary privileges.

Vulnerability scanning identifies known security findings but does
not guarantee complete security.

Multi-stage builds reduce the runtime image footprint and remove
unnecessary build tools.

Read-only filesystems restrict application modifications.

Temporary writable storage can be provided through tmpfs.

Linux capabilities allow privileged operations to be restricted
independently of user identity.

No New Privileges prevents additional privilege acquisition through
program execution.

Resource limits protect host resources and improve workload isolation.

Health checks provide application-level health information.

Restart policies provide automatic recovery following process failure.

Configuration must always be validated at runtime.

The final lab successfully combined these mechanisms into a
functional, production-oriented Docker deployment.

---

## 14. Lesson Completion

Lesson 8 - Container Security & Best Practices

Practical labs completed:

- [x] Root vs Non-root User
- [x] Docker Image Security Scanning
- [x] Docker HEALTHCHECK
- [x] CPU and Memory Resource Limits
- [x] Read-only Filesystem
- [x] Linux Capabilities and Privileges
- [x] Production-oriented Dockerfile and Docker Compose

Next lesson:

Lesson 9 - Azure Container Registry (ACR)

---

# Docker Lesson 9 - Azure Container Registry (ACR)

## 1. Lesson Overview

This lesson introduces Azure Container Registry (ACR) as a managed
container image registry within the Microsoft Azure ecosystem.

The lesson connects previously acquired Docker knowledge with
cloud-based container image distribution and infrastructure
management.

The production-oriented Docker image created during Lesson 8
was reused throughout this lesson.

Instead of building another application, the focus was placed
on the complete container image lifecycle:

- Registry provisioning
- Authentication
- Authorization
- Image tagging
- Image publishing
- Image inspection
- Image retrieval
- Runtime validation
- Digest-based image references
- Image lifecycle management
- Cloud resource cleanup

The lesson provides a foundation for automated container image
publishing through GitHub Actions and future deployments to
Azure Kubernetes Service (AKS).

### 1.1. Learning Objectives

After completing this lesson, the learner should understand:

- What Azure Container Registry is.
- Why private container registries are used.
- How ACR differs from Docker Hub.
- How Azure authentication and authorization work.
- How Azure RBAC controls registry access.
- How Docker images are tagged for remote registries.
- How images are pushed and pulled.
- How repositories, tags, manifests and digests are related.
- How image layers are stored and reused.
- How to inspect remote image metadata.
- How to deploy images using immutable digest references.
- How untagged manifests are created.
- How untagging differs from manifest deletion.
- How to safely remove temporary Azure resources.
- How to preserve local Docker images during cloud cleanup.

### 1.2. Prerequisites

The lesson builds upon the following previous topics:

- Docker fundamentals
- Dockerfile instructions
- Docker image versioning
- Docker networking
- Docker Compose
- Container registries
- Multi-stage builds
- Container security
- Azure resource groups
- Azure CLI
- Microsoft Entra ID
- Azure Role-Based Access Control

The following tools were required:

- Docker Engine
- Docker CLI
- Docker Buildx
- Azure CLI
- Bash
- Python 3
- curl
- Git

The working environment was Ubuntu running under WSL2.

### 1.3. Working Directory

The existing multi-stage build lab was reused.

```bash
cd ~/workspace/azure-learning-labs/docker/multistage-lab
```

The application source code and Dockerfiles created in earlier
lessons were preserved.

No application source code modifications were required.

---

## 2. Azure Container Registry Fundamentals

### 2.1. What Is Azure Container Registry?

Azure Container Registry is a managed Azure service used to
store and distribute container images and other supported
OCI artifacts.

ACR provides a centralized location from which authorized
systems can retrieve application images.

A container registry does not execute application containers.

Its primary responsibility is artifact storage and distribution.

Container execution requires a separate runtime environment,
such as:

- Docker Engine
- Azure Virtual Machines
- Azure Kubernetes Service
- Azure Container Apps
- Azure Container Instances

### 2.2. Container Delivery Architecture

A typical container delivery architecture looks like this:

```text
Application Source Code
          |
          v
GitHub Repository
          |
          v
CI/CD Pipeline
          |
          v
Docker Image Build
          |
          v
Security Scanning
          |
          v
Azure Container Registry
          |
          v
Deployment Environment
          |
          v
Running Application Container
```

The registry acts as the distribution point between image
creation and application deployment.

The same image can be retrieved by multiple authorized
deployment environments.

### 2.3. Why Private Container Registries Are Used

Organizations frequently develop applications that should
not be publicly accessible.

Private registries provide controlled access to application
images and associated artifacts.

Typical benefits include:

- Centralized image storage
- Identity-based authentication
- Controlled image publishing
- Controlled image retrieval
- Integration with CI/CD pipelines
- Integration with cloud deployment platforms
- Image version management
- Artifact lifecycle management
- Reduced dependency on public image distribution

Private registry access does not automatically guarantee
that stored images are secure.

Image security scanning, access control, network security,
patching and deployment policies remain necessary.

### 2.4. Docker Hub vs Azure Container Registry

| Feature | Docker Hub | Azure Container Registry |
|---|---|---|
| Primary purpose | Container image distribution | Managed Azure artifact registry |
| Public repositories | Supported | Anonymous pull can be configured where supported |
| Private repositories | Supported | Supported |
| Microsoft Entra integration | Not native Azure RBAC integration | Supported |
| Azure RBAC | Not native | Supported |
| Azure managed identities | Not native | Supported |
| AKS integration | Supported through registry authentication | Native Azure integration |
| Azure Private Link | Not an Azure-native feature | Premium SKU |
| Azure resource management | No | Yes |

Docker Hub is widely used for distributing public base images.

ACR is particularly useful when application infrastructure
and identity management are already located within Azure.

Both services can participate in the same container build
and deployment workflow.

For example, a pipeline may retrieve an Alpine base image
from Docker Hub, build an application image and publish
the resulting artifact to ACR.

### 2.5. Developer and DevOps Responsibilities

Container-related responsibilities vary between organizations.

Application developers may be responsible for:

- Application source code
- Application dependencies
- Initial Dockerfile implementation
- Application build requirements
- Application testing

DevOps and platform engineers may be responsible for:

- Dockerfile optimization
- Multi-stage build improvements
- Image security hardening
- Vulnerability scanning
- CI/CD pipeline implementation
- Registry provisioning
- Registry access management
- Image versioning strategies
- Deployment automation
- Monitoring and operational troubleshooting

These responsibilities are not mutually exclusive.

In smaller teams, a single engineer may perform several
of these functions.

---

## 3. Azure Container Registry Service Tiers

Azure Container Registry provides multiple service tiers,
also referred to as SKUs.

The primary service tiers are:

- Basic
- Standard
- Premium

### 3.1. Service Tier Comparison

The following values were used as reference information
during the lesson.

Azure service limits and feature availability may change.

| Feature | Basic | Standard | Premium |
|---|---:|---:|---:|
| Included storage | 10 GiB | 100 GiB | 500 GiB |
| Maximum storage | 40 TiB | 40 TiB | 100 TiB |
| Webhooks | 2 | 10 | 500 |
| Private registry access | Yes | Yes | Yes |
| Microsoft Entra authentication | Yes | Yes | Yes |
| Azure RBAC integration | Yes | Yes | Yes |
| Managed identity authentication | Yes | Yes | Yes |
| Private endpoints | No | No | Yes |
| Geo-replication | No | No | Yes |
| Registry IP network rules | No | No | Yes |
| Customer-managed encryption keys | No | No | Yes |

Higher service tiers provide additional capabilities,
capacity and performance characteristics.

### 3.2. Basic SKU

The Basic SKU is suitable for:

- Learning environments
- Small development environments
- Proof-of-concept projects
- Small container image repositories
- Low-volume image publishing

Basic was selected for this lesson because advanced
network isolation and geo-replication were not required.

### 3.3. Standard SKU

The Standard SKU provides increased capacity and
performance compared with Basic.

It may be appropriate for development teams and
application environments with higher registry usage.

### 3.4. Premium SKU

The Premium SKU provides additional enterprise-oriented
capabilities.

Examples include:

- Private endpoints
- Geo-replication
- Advanced network restrictions
- Customer-managed encryption keys

A private endpoint allows supported clients to access
the registry through private network connectivity.

This is different from simply requiring authentication
against a publicly reachable registry endpoint.

### 3.5. Pricing Considerations

An ACR resource can generate charges even when it is
not actively receiving or distributing images.

Approximate illustrative pricing discussed during
the lesson was:

| SKU | Approximate daily cost | Approximate 30-day cost |
|---|---:|---:|
| Basic | USD 0.17 | USD 5.10 |
| Standard | USD 0.67 | USD 20.10 |
| Premium | USD 1.67 | USD 50.10 |

These values were estimates, not verified prices for
the specific Azure subscription or deployment region.

Actual pricing depends on factors such as:

- Azure region
- Subscription agreement
- Currency
- Service tier
- Additional storage
- Applicable data transfer charges
- Additional enabled capabilities

Deleting stored images does not eliminate the base
cost of maintaining an active registry.

The temporary registry was therefore deleted at the
end of the lesson.

Official references:

- https://learn.microsoft.com/en-us/azure/container-registry/container-registry-skus
- https://azure.microsoft.com/en-us/pricing/details/container-registry/

---

## 4. Lab 1 - Environment Validation

### 4.1. Existing Docker Images

The existing application images were inspected.

```bash
docker image ls devops-go
```

The command lists locally available images associated
with the devops-go repository.

The following eight images were available:

| Image | Image ID | Reported disk usage |
|---|---|---:|
| devops-go:single | d87b92699efa | 327 MB |
| devops-go:ignored | 2a068f33d297 | 327 MB |
| devops-go:multi | ac833194a637 | 15.3 MB |
| devops-go:secure | a2b106d42158 | 15.3 MB |
| devops-go:patched | b276be2eb7a9 | 17.1 MB |
| devops-go:hardened | ec540f0540e1 | 23.7 MB |
| devops-go:healthcheck | 97be6513c414 | 23.7 MB |
| devops-go:production | 2784a6d29380 | 24.5 MB |

The production image was selected for publishing.

### 4.2. Selected Production Image

The selected image was created during Lesson 8 using
Dockerfile.production.

```dockerfile
# Stage 1 - Build the application
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

COPY go.mod main.go ./

RUN CGO_ENABLED=0 go build -trimpath -o server .

# Stage 2 - Production runtime
FROM alpine:3.24.4

RUN apk upgrade --no-cache

RUN addgroup -S -g 10001 appgroup && \
    adduser -S -D -H -u 10001 -G appgroup appuser

WORKDIR /app

COPY --from=builder /app/server ./server

USER 10001:10001

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q --spider http://127.0.0.1:8080/ || exit 1

CMD ["./server"]
```

The Dockerfile above is a reference to the existing
implementation, not a shell command.

The image incorporates:

- Multi-stage builds
- A minimal runtime environment
- Updated operating system packages
- A non-root application user
- Numeric UID and GID
- Application health checking
- A compiled Go application

The image had previously been scanned with Trivy.

At the time of the Lesson 8 production image scan,
no vulnerabilities were reported.

That result does not guarantee that the image will
remain vulnerability-free as security databases and
software dependencies change.

### 4.3. Azure CLI Validation

```bash
az version
```

This command displays the installed Azure CLI version
and installed extensions.

The observed Azure CLI version was:

```text
2.88.0
```

Installed extensions included:

```text
aks-preview       19.0.0b22
azure-firewall    2.0.1
```

### 4.4. Azure Subscription Validation

```bash
az account show \
  --query "{Subscription:name, State:state, IsDefault:isDefault}" \
  -o table
```

Command explanation:

- az account show retrieves the active Azure account context.
- --query applies a JMESPath expression.
- Subscription:name selects the subscription name.
- State:state selects the subscription state.
- IsDefault:isDefault identifies the default subscription.
- -o table produces a human-readable table.

The active subscription was enabled and selected as
the default subscription.

Validating the subscription is important before creating
or deleting Azure resources.

An authenticated Azure CLI session does not automatically
mean that the intended subscription is selected.

---

## 5. Lab 2 - Azure Container Registry Provisioning

### 5.1. Existing Resource Groups

The existing Azure resource groups were inspected.

```bash
az group list \
  --query "[].{Name:name, Location:location}" \
  -o table
```

The query selects the name and location of each
resource group.

The following resource groups existed before the lab:

| Resource group | Location |
|---|---|
| rg-app-dev | westeurope |
| NetworkWatcherRG | northeurope |
| rg-terraform-state | northeurope |
| rg-github-oidc-lab | northeurope |
| AzureBackupRG_eastus_1 | eastus |

These resource groups were outside the scope of
the ACR lesson.

They were intentionally preserved.

### 5.2. Existing Container Registries

```bash
az acr list \
  --query "[].{Name:name, ResourceGroup:resourceGroup, Location:location, SKU:sku.name}" \
  -o table
```

This command lists ACR resources in the active subscription.

The JMESPath expression selects:

- Registry name
- Resource group
- Azure region
- Registry service tier

No existing registries were returned.

### 5.3. Resource Group Creation

A dedicated resource group was created for the lesson.

```bash
az group create \
  --name rg-docker-acr-lab \
  --location westeurope \
  --output table
```

Parameter explanation:

| Parameter | Purpose |
|---|---|
| az group create | Creates an Azure resource group |
| --name | Specifies the resource group name |
| --location | Specifies the resource group metadata location |
| --output table | Displays the result as a table |

A dedicated resource group simplifies:

- Resource organization
- Lab isolation
- Resource discovery
- Cost attribution
- Cleanup

The resource group was created successfully.

### 5.4. Registry Naming Requirements

Azure Container Registry names must be globally unique.

The registry name becomes part of the registry login server.

The selected name was:

```text
acrdevopslab2026
```

The resulting login server was:

```text
acrdevopslab2026.azurecr.io
```

Registry names must satisfy Azure naming requirements,
including the supported alphanumeric character set
and length restrictions.

The selected name used lowercase letters and numbers.

### 5.5. Registry Name Availability

```bash
az acr check-name \
  --name acrdevopslab2026 \
  --output json
```

The command checks whether the requested registry name
is available.

The observed result included:

```json
{
  "nameAvailable": true,
  "availableLoginServerName": "acrdevopslab2026.azurecr.io",
  "message": null,
  "reason": null
}
```

The availability check confirmed that the selected
name could be used at the time of the test.

Name availability may change before a later deployment.

Anyone reproducing the lab should check the desired
registry name again.

### 5.6. Initial Registry Creation Attempt

The initial registry creation command was:

```bash
az acr create \
  --resource-group rg-docker-acr-lab \
  --name acrdevopslab2026 \
  --location westeurope \
  --sku Basic \
  --admin-enabled false \
  --public-network-enabled true \
  --output table
```

Parameter explanation:

| Parameter | Purpose |
|---|---|
| --resource-group | Selects the target resource group |
| --name | Specifies the registry name |
| --location | Specifies the registry deployment region |
| --sku Basic | Selects the Basic service tier |
| --admin-enabled false | Disables the registry admin account |
| --public-network-enabled true | Enables public network connectivity |
| --output table | Produces a tabular result |

The registry creation attempt failed.

### 5.7. Regional Deployment Troubleshooting

Azure returned an error with the following code:

```text
RequestDisallowedByAzure
```

The error indicated that the selected location was
not currently accepting new customers for the requested
deployment.

The error referenced:

```text
https://aka.ms/locationineligible
```

The registry name had already passed the availability check.

The failure was therefore not caused by the selected
registry name.

The reported restriction concerned the deployment location.

The registry deployment was retried using North Europe.

```bash
az acr create \
  --resource-group rg-docker-acr-lab \
  --name acrdevopslab2026 \
  --location northeurope \
  --sku Basic \
  --admin-enabled false \
  --public-network-enabled true \
  --output table
```

The second deployment succeeded.

The registry was created on December 3, 2026.

### 5.8. Resource Group Location vs Resource Location

The final deployment used the following locations:

```text
Resource group location: West Europe
ACR resource location:   North Europe
```

An Azure resource group is a logical management container.

Its location primarily determines where resource group
metadata is stored.

Resources inside a resource group can be deployed
to different supported Azure regions.

The resource group did not need to be recreated
in North Europe.

The registry itself was deployed to North Europe.

### 5.9. Registry Configuration Validation

```bash
az acr show \
  --name acrdevopslab2026 \
  --resource-group rg-docker-acr-lab \
  --query '{
    Name:name,
    Location:location,
    SKU:sku.name,
    LoginServer:loginServer,
    ProvisioningState:provisioningState,
    AdminEnabled:adminUserEnabled,
    PublicNetworkAccess:publicNetworkAccess,
    AnonymousPullEnabled:anonymousPullEnabled,
    RoleAssignmentMode:roleAssignmentMode
  }' \
  --output json
```

The command retrieves the registry configuration
from Azure.

The JMESPath expression selects only the properties
required for validation.

The observed configuration was:

```json
{
  "AdminEnabled": false,
  "AnonymousPullEnabled": false,
  "Location": "northeurope",
  "LoginServer": "acrdevopslab2026.azurecr.io",
  "Name": "acrdevopslab2026",
  "ProvisioningState": "Succeeded",
  "PublicNetworkAccess": "Enabled",
  "RoleAssignmentMode": "LegacyRegistryPermissions",
  "SKU": "Basic"
}
```

### 5.10. Configuration Analysis

ProvisioningState Succeeded confirmed that the
registry deployment completed successfully.

AdminEnabled false confirmed that the registry's
built-in admin account was disabled.

AnonymousPullEnabled false confirmed that anonymous
image retrieval was disabled.

PublicNetworkAccess Enabled indicated that the
registry endpoint could be accessed through supported
public network connectivity.

Public network access and anonymous access are
different concepts.

A publicly reachable registry endpoint can still
require authentication and authorization.

The lab registry was publicly reachable but did
not allow anonymous image pulls.

### 5.11. Registry Login Server

The login server identifies the registry endpoint.

```text
acrdevopslab2026.azurecr.io
```

Docker uses this hostname when authenticating,
publishing and retrieving images.

The login server is not the same as the Azure
Resource Manager resource ID.

The resource ID identifies the Azure resource
within the Azure management hierarchy.

The login server identifies the registry endpoint
used by container clients.

---

## 6. Authentication and Authorization

### 6.1. Authentication

Authentication establishes the identity of a user,
application or workload.

It answers the question:

```text
Who is attempting to access the registry?
```

Azure Container Registry supports identity-based
authentication mechanisms.

Examples include:

- Microsoft Entra user identities
- Service principals
- Managed identities
- Supported workload identity federation workflows

### 6.2. Authorization

Authorization determines which operations an
authenticated identity is permitted to perform.

It answers the question:

```text
What is this identity allowed to do?
```

Successful authentication does not automatically
grant permission to push or pull images.

The authenticated identity must also have
appropriate registry permissions.

### 6.3. Registry Admin Account

ACR provides an optional built-in admin account.

The admin account uses registry-specific credentials.

It was intentionally disabled in this lesson.

Identity-based access is generally preferable
because permissions can be assigned to individual
identities and workloads.

Disabling the admin account does not prevent
authorized Microsoft Entra identities from
accessing the registry.

### 6.4. Azure Role-Based Access Control

Azure RBAC controls access through role assignments.

A role assignment consists of:

```text
Security Principal
        +
Role Definition
        +
Scope
```

The security principal identifies the user,
group, service principal or managed identity.

The role definition specifies allowed operations.

The scope determines where the permissions apply.

Azure role assignments can exist at different scopes:

```text
Management Group
       |
Subscription
       |
Resource Group
       |
Individual Resource
```

Permissions assigned at a higher scope may be
inherited by resources at lower scopes.

### 6.5. Registry Permission Modes

The registry reported:

```text
LegacyRegistryPermissions
```

This identifies the classic registry permission mode.

ACR also supports a permission mode that combines
Azure RBAC with repository-level ABAC conditions.

ABAC stands for Attribute-Based Access Control.

The permission mode affects which role definitions
and authorization mechanisms are appropriate.

The classic AcrPull and AcrPush roles discussed
in this lab apply to the classic registry
permission model.

Repository-scoped access in ABAC-enabled registries
requires the corresponding repository roles and
supported conditions.

### 6.6. Common Classic ACR Roles

| Role | Typical permissions |
|---|---|
| AcrPull | Pull container images |
| AcrPush | Push and pull container images |
| AcrDelete | Delete registry artifacts |

AcrPush does not automatically grant artifact
deletion permissions.

Separating publishing permissions from deletion
permissions supports the principle of least privilege.

### 6.7. Example Enterprise Access Model

```text
CI/CD Identity
      |
      | AcrPush
      v
Azure Container Registry
      ^
      | AcrPull
      |
AKS Kubelet Identity
```

In a classic RBAC registry, a CI/CD publishing
identity may require AcrPush.

An AKS kubelet identity may require AcrPull
to retrieve application images.

The deployment identity should not receive
image publishing permissions unless required.

A production access model must also consider
the selected registry permission mode.

### 6.8. Retrieving the Registry Resource ID

```bash
ACR_ID=$(az acr show \
  --name acrdevopslab2026 \
  --resource-group rg-docker-acr-lab \
  --query id \
  --output tsv)
```

The command retrieves the Azure resource ID
and stores it in a Bash variable.

The syntax:

```bash
VARIABLE=$(command)
```

is Bash command substitution.

The command inside the parentheses is executed,
and its standard output is assigned to the variable.

The --query id parameter selects only the
Azure resource ID.

The --output tsv parameter returns the value
without JSON quotation marks or table headers.

The variable was inspected using:

```bash
echo "$ACR_ID"
```

The resource ID follows this general structure:

```text
/subscriptions/<subscription-id>/resourceGroups/rg-docker-acr-lab/providers/Microsoft.ContainerRegistry/registries/acrdevopslab2026
```

The actual subscription identifier is intentionally
not included in this documentation.

### 6.9. Inspecting Existing Role Assignments

```bash
az role assignment list \
  --assignee "$(az ad signed-in-user show --query id -o tsv)" \
  --scope "$ACR_ID" \
  --include-inherited \
  --include-groups \
  --query "[].{Role:roleDefinitionName, Scope:scope}" \
  --output table
```

Command explanation:

- az role assignment list retrieves Azure role assignments.
- --assignee identifies the security principal.
- az ad signed-in-user show retrieves the current user.
- --query id selects the user's object ID.
- --scope restricts the requested scope to the registry.
- --include-inherited includes inherited assignments.
- --include-groups includes applicable group assignments.
- --query selects role names and assignment scopes.
- --output table displays the result.

The nested command substitution dynamically
retrieves the signed-in user's object ID.

The object ID did not need to be manually copied.

### 6.10. Observed Role Assignments

The command returned two Owner role assignments
at subscription scope.

These assignments applied to the registry
through inheritance.

The exact reason why two Owner assignments
were returned was not investigated further.

No new role assignments were created.

The existing permissions were sufficient for
the subsequent registry operations.

Successful image publishing and deletion later
confirmed that the current identity had the
required effective permissions.

### 6.11. Least Privilege Considerations

The Owner role provides broad Azure permissions.

It was already assigned to the user before the lab.

Owner should not be assigned to an automated
image publishing identity merely to allow Docker push.

Production automation should receive only the
permissions required for its intended operations.

---

## 7. Lab 3 - Registry Authentication

### 7.1. Azure CLI Login vs Registry Login

The following commands have different purposes:

| Command | Purpose |
|---|---|
| az login | Authenticates an identity to Azure CLI |
| az acr login | Authenticates Docker to a selected ACR |
| docker login | Authenticates Docker to a registry |

The Azure CLI session was already authenticated.

A separate registry authentication operation
was performed for Docker.

### 7.2. Authenticate Docker to ACR

```bash
az acr login --name acrdevopslab2026
```

Observed result:

```text
Login Succeeded
```

The command uses the existing Azure authentication
context to obtain registry authentication credentials
and configure Docker authentication.

The registry admin account was not used.

No registry admin password was manually generated
or copied.

### 7.3. Token-Based Authentication

The authentication flow can be represented as:

```text
Authenticated Azure CLI Identity
               |
               v
Registry Authentication Token
               |
               v
Docker Authentication Configuration
               |
               v
Authorized Registry Operations
```

The registry authentication credentials are
time-limited.

Long-running workflows may need to refresh
authentication.

Successful login does not guarantee that every
registry operation is authorized.

Azure RBAC and registry permissions still
determine which operations are allowed.

### 7.4. Credential Security

Authentication tokens and registry credentials
must not be committed to Git repositories.

Production CI/CD workflows should preferably
use supported short-lived identity mechanisms
instead of long-lived manually managed credentials.

The registry authentication configuration was
removed from Docker during final cleanup.

---

## 8. Lab 4 - Docker Image Tagging

### 8.1. Docker Image Reference Structure

A remote Docker image reference can contain:

```text
registry/repository:tag
```

For this lab:

```text
Registry:   acrdevopslab2026.azurecr.io
Repository: devops-go
Tag:        1.0.0
```

Complete image reference:

```text
acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

The registry hostname tells Docker which
registry should receive or provide the image.

### 8.2. Local Image Reference

The existing production image was:

```text
devops-go:production
```

This local reference did not include the
ACR hostname.

A new reference was required before publishing
the image to ACR.

### 8.3. Tagging the Production Image

```bash
docker tag \
  devops-go:production \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

The docker tag command creates an additional
reference to an existing image.

The first argument identifies the source image.

The second argument identifies the new
image reference.

This operation does not rebuild the application.

It does not create another independent copy
of every filesystem layer.

### 8.4. Image Tagging Architecture

```text
devops-go:production
          |
          v
    Existing Image
          ^
          |
acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

Both references point to the same local image.

### 8.5. Tag Validation

```bash
docker image ls devops-go
```

This command lists the original local image references.

```bash
docker image ls acrdevopslab2026.azurecr.io/devops-go
```

This command lists the newly created ACR image reference.

Both references reported:

```text
Image ID:   2784a6d29380
Disk usage: 24.5 MB
```

### 8.6. Detailed Image Inspection

```bash
docker image inspect devops-go:production \
  --format 'Image ID: {{.Id}}
Repository Tags: {{json .RepoTags}}'
```

The --format parameter uses a Go template
to select specific image metadata.

The .Id field contains the full image ID.

The .RepoTags field contains associated
repository tags.

The json template function formats the
selected value as JSON.

Observed full image ID:

```text
sha256:2784a6d293805211439605e2d663d5746ee81875eeb0123fa3fdd006fbd7172c
```

Observed repository tags:

```json
[
  "acrdevopslab2026.azurecr.io/devops-go:1.0.0",
  "devops-go:production"
]
```

This confirmed that both tags referred
to the same image.

### 8.7. Image Versioning

The tag 1.0.0 was selected as a simple
semantic versioning example.

Semantic versioning commonly uses:

```text
MAJOR.MINOR.PATCH
```

For example:

```text
1.0.0
1.1.0
1.1.1
2.0.0
```

Docker does not enforce semantic versioning.

Tags are labels whose meaning is determined
by the publishing workflow and organizational
versioning conventions.

---

## 9. Lab 5 - Publishing an Image to ACR

### 9.1. Docker Push

The production image was published using:

```bash
docker push acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

Docker identified the target registry
from the image reference.

The authenticated registry session was used
to authorize the publishing operation.

### 9.2. Observed Push Output

```text
The push refers to repository [acrdevopslab2026.azurecr.io/devops-go]
ae0ebb7db10a: Pushed
34f36e4a0ddb: Pushed
23a4a8188124: Pushed
bab10c3db59a: Pushed
75f1d9657d88: Pushed
1.0.0: digest: sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52 size: 1363
```

The push completed successfully.

Five transfer entries were reported.

Subsequent manifest inspection confirmed
that the image contained five filesystem layers.

### 9.3. Push Operation Concept

A simplified image publishing workflow is:

```text
Docker Client
      |
      v
Registry Authentication
      |
      v
Authorization Check
      |
      v
Check Required Content
      |
      v
Upload Missing Blobs
      |
      v
Publish Manifest
      |
      v
Associate Repository Tag
```

Registries use content-addressed storage.

Existing content can be reused instead of
being uploaded again when the registry
already has the required blobs.

The exact transfer behavior depends on the
registry, client and available content.

### 9.4. Manifest Digest

The published manifest digest was:

```text
sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

The digest identifies the published manifest
according to its content.

SHA-256 produces a 256-bit hash, represented
here as a hexadecimal string.

A change to the manifest content produces
a different digest.

### 9.5. Manifest Size

The push output reported:

```text
size: 1363
```

This represents the manifest size in bytes.

It does not represent the complete container
image size.

The complete image also includes:

- Image configuration
- Filesystem layers

The difference was examined in a later lab.

---

## 10. Lab 6 - Repositories, Tags, Digests and Manifests

### 10.1. Registry Repository Discovery

```bash
az acr repository list \
  --name acrdevopslab2026 \
  --output table
```

Observed result:

```text
Result
---------
devops-go
```

This confirmed that the published image
repository existed in ACR.

A repository is a logical collection of
related image artifacts.

A registry can contain multiple repositories.

### 10.2. Repository Tag Discovery

```bash
az acr repository show-tags \
  --name acrdevopslab2026 \
  --repository devops-go \
  --output table
```

Observed result:

```text
Result
--------
1.0.0
```

The tag was successfully associated with
the remote manifest.

### 10.3. Registry, Repository and Tag Relationships

```text
Azure Container Registry
        |
        +-- Repository: devops-go
                 |
                 +-- Tag: 1.0.0
                          |
                          +-- Manifest
                                   |
                                   +-- Configuration
                                   |
                                   +-- Filesystem layers
```

A registry can contain many repositories.

A repository can contain many manifests.

A manifest can be referenced by multiple tags.

A manifest may also exist without any tags.

### 10.4. Tag vs Digest

A tag is a human-readable reference.

Examples:

```text
1.0.0
stable
latest
production
```

A digest identifies specific content.

Example:

```text
sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

Tags are normally mutable unless protected
by registry controls or publishing policies.

A tag can be reassigned to another manifest.

A digest cannot identify different manifest
content without changing.

However, digest immutability does not mean
that the referenced content cannot be deleted.

### 10.5. Image ID vs Manifest Digest

The local Docker image ID was:

```text
sha256:2784a6d293805211439605e2d663d5746ee81875eeb0123fa3fdd006fbd7172c
```

The remote manifest digest was:

```text
sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

These identifiers are different because
they identify different objects.

For the image examined in this lab:

- The image ID matched the image configuration digest.
- The registry digest identified the image manifest.

The manifest references the configuration
and filesystem layers.

### 10.6. Retrieving Registry Manifest Metadata

```bash
az acr manifest show-metadata \
  --registry acrdevopslab2026 \
  --name devops-go:1.0.0 \
  --output json
```

Parameter explanation:

| Parameter | Purpose |
|---|---|
| az acr manifest show-metadata | Retrieves manifest metadata |
| --registry | Selects the ACR instance |
| --name | Selects the repository and image reference |
| --output json | Returns structured JSON |

The command returned a preview warning:

```text
Command group 'acr manifest' is in preview and under development.
```

The warning did not indicate that the
operation failed.

The command completed successfully.

Preview command groups may change in
future Azure CLI versions.

### 10.7. Observed Manifest Metadata

The returned metadata included:

```json
{
  "changeableAttributes": {
    "deleteEnabled": true,
    "listEnabled": true,
    "readEnabled": true,
    "writeEnabled": true
  },
  "createdTime": "2026-12-03T09:50:36.8110609Z",
  "digest": "sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52",
  "lastUpdateTime": "2026-12-03T09:50:36.8110609Z",
  "name": "1.0.0",
  "signed": false
}
```

The digest matched the digest returned
by docker push.

The returned signed property was false.

This means that the inspected metadata
did not mark the artifact as signed.

It should not be interpreted as a complete
verification of every possible external
signature or attestation mechanism.

### 10.8. Changeable Attributes

The returned attributes describe artifact
operation settings.

| Attribute | Meaning |
|---|---|
| deleteEnabled | Deletion is enabled |
| listEnabled | Listing is enabled |
| readEnabled | Reading is enabled |
| writeEnabled | Writing is enabled |

These settings do not replace Azure RBAC.

An identity must still have the appropriate
authorization to perform an operation.

### 10.9. Remote Manifest Inspection with Docker Buildx

```bash
docker buildx imagetools inspect \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

The imagetools inspect command retrieves
image information from a registry.

Unlike docker image inspect, it does not
simply inspect a locally stored image.

Observed result:

```text
Name:      acrdevopslab2026.azurecr.io/devops-go:1.0.0
MediaType: application/vnd.docker.distribution.manifest.v2+json
Digest:    sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

The digest matched both the push result
and Azure CLI metadata.

### 10.10. Manifest Media Type

The observed media type was:

```text
application/vnd.docker.distribution.manifest.v2+json
```

This identifies a Docker Distribution
Schema 2 image manifest.

The inspected artifact was not an OCI
image index or a Docker manifest list.

It was a single image manifest.

Later Azure metadata identified the
platform as linux/amd64.

### 10.11. Image Manifest vs Image Index

A single-platform image manifest
references an image configuration
and filesystem layers.

```text
Image Manifest
      |
      +-- Configuration
      |
      +-- Layer 1
      +-- Layer 2
      +-- Layer 3
```

A multi-platform image index or manifest
list can reference several platform-specific
image manifests.

```text
Image Index
      |
      +-- linux/amd64 Manifest
      |
      +-- linux/arm64 Manifest
```

A compatible client can select the
appropriate platform-specific manifest.

Multi-platform publishing was discussed
conceptually but was not performed
during this lesson.

### 10.12. Raw Manifest Inspection

```bash
docker buildx imagetools inspect --raw \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0 \
  | python3 -m json.tool
```

Command explanation:

- docker buildx imagetools inspect retrieves remote metadata.
- --raw requests the raw manifest representation.
- The pipe passes standard output to another command.
- python3 starts the Python interpreter.
- -m json.tool executes Python's JSON formatting module.

The Python module parses and formats
the JSON document for readability.

It does not modify the remote registry.

It does not rebuild the image.

It does not perform vulnerability scanning.

### 10.13. Observed Raw Manifest

The manifest contained the following structure:

```json
{
  "schemaVersion": 2,
  "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
  "config": {
    "mediaType": "application/vnd.docker.container.image.v1+json",
    "size": 2432,
    "digest": "sha256:2784a6d293805211439605e2d663d5746ee81875eeb0123fa3fdd006fbd7172c"
  },
  "layers": [
    {
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 3853673,
      "digest": "sha256:881fc932939efef04ca120ad44bbd2c0917851eb247aa4995428afb1e80ede17"
    },
    {
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 3261432,
      "digest": "sha256:9dfed39a34d8404613906a25c936922e443a6d6bbc544d38795115f4c23b6b3e"
    },
    {
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 925,
      "digest": "sha256:196a8dbc72928e5a2831b0b2c0271f8cff570725fb299e48625b1b603e4f982d"
    },
    {
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 93,
      "digest": "sha256:039fc5373ef8c246a927de9662dd26c1adc7b862a755d89a2341f4ab7a526b0c"
    },
    {
      "mediaType": "application/vnd.docker.image.rootfs.diff.tar.gzip",
      "size": 4907907,
      "digest": "sha256:10bedc3e67946046fdd3c4fb6df8a2f40f7d2f65dd0cb631e92428f9a962509b"
    }
  ]
}
```

### 10.14. Image Configuration Analysis

The configuration descriptor reported:

```text
Size: 2432 bytes
```

The configuration digest exactly matched
the local Docker image ID.

The image configuration describes
image properties and runtime defaults.

Examples include:

- Operating system
- CPU architecture
- Default user
- Environment variables
- Working directory
- Entrypoint
- Default command
- Health check configuration
- Root filesystem layer information

The configuration is a separate object
referenced by the manifest.

### 10.15. Filesystem Layer Analysis

The manifest contained five compressed
filesystem layers.

| Layer | Compressed size | Inferred origin |
|---|---:|---|
| 1 | 3,853,673 B | Alpine base filesystem |
| 2 | 3,261,432 B | Operating system package upgrades |
| 3 | 925 B | Application user and group creation |
| 4 | 93 B | Working directory creation |
| 5 | 4,907,907 B | Compiled application binary |

The layer origins were inferred from
the Dockerfile instructions and the
observed layer sizes.

The individual layer contents were not
independently extracted to verify this mapping.

### 10.16. Metadata Instructions vs Filesystem Changes

Some Dockerfile instructions primarily
modify image configuration.

Examples include:

```dockerfile
USER 10001:10001
EXPOSE 8080
CMD ["./server"]
```

The HEALTHCHECK instruction also
defines runtime metadata.

These instructions do not necessarily
create additional filesystem content layers.

Instructions such as RUN and COPY
can create filesystem changes.

WORKDIR can also create a directory
when the target directory does not exist.

### 10.17. Multi-Stage Build Verification

The runtime manifest contained the
final Alpine runtime filesystem
and application-related changes.

The Go compiler and build-stage
filesystem were not part of the
final runtime image.

This is consistent with the multi-stage
Dockerfile implementation.

The builder stage was used to compile
the application.

Only the required compiled application
binary was copied into the runtime stage.

### 10.18. Compressed Layer Size Calculation

The combined size of the five
compressed filesystem layers was:

```text
3,853,673
3,261,432
      925
       93
4,907,907
---------
12,024,030 bytes
```

This corresponds to approximately:

```text
12.02 MB
11.47 MiB
```

The local Docker image reported:

```text
24.5 MB disk usage
```

The compressed layer total was approximately
51 percent smaller than the reported
local disk usage.

These values use different storage
representations and accounting methods.

The comparison should not be interpreted
as an exact measurement of Azure
billable storage or network transfer.

### 10.19. Manifest and Configuration Overhead

| Component | Size |
|---|---:|
| Compressed filesystem layers | 12,024,030 B |
| Image configuration | 2,432 B |
| Manifest | 1,363 B |
| Combined descriptor and blob sizes | 12,027,825 B |

The calculation includes the observed
manifest, configuration and compressed
layer sizes.

It does not include registry implementation
overhead or other possible associated artifacts.

---

## 11. Lab 7 - Image Retrieval and Runtime Validation

### 11.1. Objective

Publishing an image does not prove that
it can be successfully retrieved and
executed.

The next lab validated:

- Registry image retrieval
- Manifest digest consistency
- Local image identity
- Application startup
- HTTP connectivity
- Container health
- Non-root execution

### 11.2. Removing the Local ACR Reference

The local ACR tag was removed before
performing the pull test.

```bash
docker image rm \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

The original devops-go:production
reference was intentionally preserved.

The subsequent image listing confirmed
that the ACR tag was absent while
all eight original image references
remained available.

The immediate removal output was not
retained in the lab transcript.

### 11.3. Validate Local Image References

```bash
docker image ls devops-go

docker image ls acrdevopslab2026.azurecr.io/devops-go
```

The original eight image references
were still available.

The ACR-specific image listing was empty.

This confirmed that removing the ACR
reference did not remove the original
production image.

### 11.4. Pull the Image from ACR

```bash
docker pull \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

The pull completed successfully.

The returned digest was:

```text
sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

The status reported:

```text
Status: Downloaded newer image for acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

The status message does not necessarily
mean that a new application version
was downloaded.

The original production image remained
in the local Docker storage.

Existing local content could therefore
be reused.

This test validated registry access
and retrieval of the image reference.

It was not a completely cold pull
from a clean Docker host.

### 11.5. Inspect the Retrieved Image

```bash
docker image inspect \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0 \
  --format 'Image ID: {{.Id}}
Repository Tags: {{json .RepoTags}}
Repository Digests: {{json .RepoDigests}}'
```

The command inspected:

- Local image ID
- Associated repository tags
- Known repository digest references

The observed image ID was:

```text
sha256:2784a6d293805211439605e2d663d5746ee81875eeb0123fa3fdd006fbd7172c
```

The original production tag and the
ACR tag referred to the same image.

The repository digest reference was:

```text
acrdevopslab2026.azurecr.io/devops-go@sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

### 11.6. Digest Consistency Validation

The same manifest digest was observed
through five different operations:

| Operation | Digest match |
|---|---|
| docker push | Yes |
| az acr manifest show-metadata | Yes |
| docker buildx imagetools inspect | Yes |
| docker pull | Yes |
| docker image inspect RepoDigests | Yes |

This confirmed that the inspected
and retrieved image reference
corresponded to the published manifest.

### 11.7. Run the Retrieved Image

The production-oriented runtime
configuration from Lesson 8 was reused.

```bash
docker run -d \
  --name devops-go-acr-test \
  --cpus=0.5 \
  --memory=128m \
  --memory-swap=128m \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=16m \
  --cap-drop=ALL \
  --security-opt=no-new-privileges:true \
  -p 127.0.0.1:8092:8080 \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

### 11.8. Runtime Parameter Explanation

| Parameter | Purpose |
|---|---|
| -d | Runs the container in detached mode |
| --name | Assigns a recognizable container name |
| --cpus=0.5 | Limits CPU usage to half of one CPU |
| --memory=128m | Limits container memory |
| --memory-swap=128m | Configures total memory plus swap equal to the memory limit |
| --read-only | Makes the root filesystem read-only |
| --tmpfs | Provides temporary writable memory-backed storage |
| --cap-drop=ALL | Removes default Linux capabilities |
| --security-opt | Applies additional runtime security options |
| -p | Publishes the application port |
| Image reference | Selects the image retrieved from ACR |

The memory and memory-swap settings
were configured to prevent additional
container swap usage where supported.

### 11.9. Temporary Filesystem Options

The tmpfs configuration was:

```text
/tmp:rw,noexec,nosuid,size=16m
```

| Option | Meaning |
|---|---|
| /tmp | Mount location inside the container |
| rw | Allows reading and writing |
| noexec | Prevents direct execution from the mount |
| nosuid | Disables set-user-ID and set-group-ID effects |
| size=16m | Limits the temporary filesystem size |

The noexec option does not prevent
an interpreter from reading a script
stored on the filesystem.

### 11.10. Port Publishing

The port configuration was:

```text
127.0.0.1:8092:8080
```

This maps:

```text
Local host address: 127.0.0.1
Local host port:    8092
Container port:     8080
```

Binding to 127.0.0.1 limits the published
port to the host loopback interface
under normal Docker networking behavior.

The application was not intentionally
published to every host network interface.

### 11.11. Container Status Validation

```bash
docker ps --filter name=devops-go-acr-test
```

The command filters the running
container listing by container name.

The observed container ID was:

```text
f9e81ef6a3b7fdab409ca1e46a0f34561b7e9862569d505611dcedc11cbd1045
```

The container was running and healthy.

### 11.12. HTTP Application Validation

```bash
curl http://127.0.0.1:8092
```

Observed response:

```text
Hello from Docker Multi-stage Build Lab!
```

This confirmed that the retrieved
application image could start and
serve HTTP requests.

### 11.13. Application Log Validation

```bash
docker logs devops-go-acr-test
```

Observed log:

```text
2026/12/03 11:04:56 Server listening on port 8080
```

The application successfully started
its HTTP server.

### 11.14. Non-root User Validation

```bash
docker exec devops-go-acr-test id
```

The docker exec command runs an
additional process inside an
existing container.

The id command displays the
effective user and group identity.

The observed result confirmed:

```text
UID: 10001
GID: 10001
User: appuser
Group: appgroup
```

The application image retained its
non-root execution configuration.

### 11.15. Runtime Validation Summary

| Validation | Result |
|---|---|
| Registry authentication | Successful |
| Image pull | Successful |
| Manifest digest consistency | Confirmed |
| Container startup | Successful |
| Container health | Healthy |
| HTTP application response | Successful |
| Application logs | Valid |
| Non-root user | Confirmed |

The runtime security flags were
applied through docker run.

Their individual effective cgroup,
filesystem and capability settings
were not independently revalidated
during this ACR lesson.

Those mechanisms had been examined
in detail during Lesson 8.

The application was executed locally
under Docker in WSL2.

ACR stored and distributed the image.

ACR did not execute the container.

---

## 12. Lab 8 - Digest Pinning

### 12.1. Why Tags Can Be Insufficient

A deployment using the following
image reference depends on the
current meaning of a mutable tag:

```text
acrdevopslab2026.azurecr.io/devops-go:1.0.0
```

A later publishing operation could
potentially reassign that tag.

Unless protected by registry policy,
the same tag may refer to different
content over time.

### 12.2. Digest-Based Image References

A digest-based reference selects
specific manifest content.

The syntax is:

```text
registry/repository@sha256:<digest>
```

The separator differs from the
tag-based reference.

```text
Tag reference:    repository:tag
Digest reference: repository@sha256:digest
```

Digest pinning improves deployment
consistency and artifact traceability.

It does not guarantee that the
artifact will remain available
indefinitely.

The registry must retain the
referenced manifest and required blobs.

### 12.3. Stop and Remove the Test Container

The following cleanup commands
were requested before the next test:

```bash
docker stop devops-go-acr-test

docker rm devops-go-acr-test
```

The immediate command output was
not retained.

The final cleanup later confirmed
that the container no longer existed.

### 12.4. Retrieve the Manifest Digest Dynamically

```bash
ACR_DIGEST=$(az acr manifest show-metadata \
  --registry acrdevopslab2026 \
  --name devops-go:1.0.0 \
  --query digest \
  --output tsv)
```

The Azure CLI command retrieves
manifest metadata.

The JMESPath query selects only
the digest property.

The TSV output format returns
the digest as a plain value.

Bash command substitution assigns
that value to ACR_DIGEST.

### 12.5. Validate the Digest Variable

```bash
echo "$ACR_DIGEST"
```

Observed value:

```text
sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

The Azure CLI preview warning
was displayed separately from
the retrieved digest value.

The warning did not prevent
successful variable assignment.

### 12.6. Construct the Full Image Reference

```bash
ACR_IMAGE="acrdevopslab2026.azurecr.io/devops-go@${ACR_DIGEST}"
```

The variable contains:

- Registry login server
- Repository name
- Digest separator
- Manifest digest

The syntax ${ACR_DIGEST} explicitly
identifies the Bash variable name
inside the larger string.

Double quotation marks allow
variable expansion while preserving
the resulting value as a single string.

### 12.7. Validate the Constructed Reference

```bash
echo "$ACR_IMAGE"
```

Expected and subsequently confirmed value:

```text
acrdevopslab2026.azurecr.io/devops-go@sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

### 12.8. Observed Bash Variable Troubleshooting

During the practical lab, the
ACR_IMAGE assignment was initially
skipped.

The following command was executed:

```bash
docker pull "$ACR_IMAGE"
```

Docker returned:

```text
invalid reference format
```

The same error occurred during
a repeated attempt.

The variables were inspected:

```bash
echo "ACR_DIGEST: $ACR_DIGEST"

echo "ACR_IMAGE: $ACR_IMAGE"
```

The output showed that:

```text
ACR_DIGEST: sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
ACR_IMAGE:
```

The digest variable was populated.

The complete image reference variable
was empty.

Docker therefore received an empty
image reference.

The failure was caused by the missing
local variable assignment, not by:

- Azure authentication
- Azure RBAC
- Registry availability
- Missing remote manifest
- Invalid manifest digest

### 12.9. Resolve the Variable Assignment

```bash
ACR_IMAGE="acrdevopslab2026.azurecr.io/devops-go@${ACR_DIGEST}"

echo "$ACR_IMAGE"

docker pull "$ACR_IMAGE"
```

The corrected command completed successfully.

The observed status included:

```text
Status: Image is up to date for acrdevopslab2026.azurecr.io/devops-go@sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

The local Docker content was already
available.

The successful operation confirmed
that the digest-based reference
was valid.

### 12.10. Bash Variable Scope

The variables ACR_DIGEST and ACR_IMAGE
were defined in the current Bash session.

They are not automatically persisted
across unrelated terminal sessions.

They must be recreated when required
in a new shell.

Exporting a variable makes it
available to child processes.

Exporting alone does not permanently
save a variable across terminal sessions.

The Docker command did not require
the variable to be exported because
Bash expanded the variable before
executing Docker.

### 12.11. Production Deployment Considerations

Digest pinning is useful for:

- Reproducible deployments
- Artifact traceability
- Controlled rollbacks
- Deployment auditing
- Preventing unexpected tag reassignment
- Associating a deployment with a scanned artifact

Digest pinning must be combined with
appropriate artifact retention policies.

Deleting a pinned manifest can prevent
future deployment or rollback operations.

A running container may continue to
operate using its locally available image.

A replacement container on another
host may fail to retrieve the deleted image.

---

## 13. Lab 9 - Image Lifecycle Management

### 13.1. Multiple Tags Referencing One Manifest

A single manifest can be associated
with multiple tags.

The lab added a second tag to
the existing production image.

```bash
docker tag \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0 \
  acrdevopslab2026.azurecr.io/devops-go:stable
```

The new tag referenced the same
local image.

No application rebuild was performed.

### 13.2. Publish the Additional Tag

```bash
docker push \
  acrdevopslab2026.azurecr.io/devops-go:stable
```

The observed final push line was:

```text
stable: digest: sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52 size: 1363
```

The digest matched the existing
1.0.0 manifest.

The complete layer transfer output
was not retained.

Layer reuse is expected for existing
content, but individual layer reuse
messages were not directly verified
during this second push.

### 13.3. List Remote Tags

```bash
az acr repository show-tags \
  --name acrdevopslab2026 \
  --repository devops-go \
  --output table
```

Observed result:

```text
Result
--------
1.0.0
stable
```

The repository contained two tags.

### 13.4. Detailed Tag Metadata

```bash
az acr repository show-tags \
  --name acrdevopslab2026 \
  --repository devops-go \
  --detail \
  --query "[].{Tag:name, Digest:digest, Created:createdTime}" \
  --output table
```

The --detail parameter requests
additional tag metadata.

The JMESPath expression selects:

- Tag name
- Manifest digest
- Tag creation time

Observed result:

| Tag | Digest prefix | Created UTC |
|---|---|---|
| 1.0.0 | 7156b61fbacf | 2026-12-03T09:50:36.8110609Z |
| stable | 7156b61fbacf | 2026-12-03T11:47:40.8414449Z |

Both full digests were identical.

The tags had different creation times
because the stable tag was added later.

### 13.5. Multiple Tag Architecture

```text
Tag: 1.0.0 --------+
                  |
                  v
            Same Manifest
                  ^
                  |
Tag: stable -------+
                  |
                  v
        Configuration and Layers
```

Multiple tags do not necessarily
represent multiple independent images.

The tags can refer to the same
manifest and shared image content.

### 13.6. Tagging Strategies

Common image tagging conventions include:

| Tag example | Intended meaning |
|---|---|
| 1.0.0 | Application release version |
| stable | Approved stable release |
| latest | Current image according to publishing policy |
| dev | Development image |
| staging | Staging environment image |
| production | Production-oriented image |
| git commit SHA | Source revision identifier |

These meanings are conventions.

Docker does not automatically
determine whether an image is
stable, secure or production-ready
based on its tag.

The publishing process must enforce
the intended meaning.

### 13.7. Untagging vs Manifest Deletion

Untagging removes a tag reference.

Manifest deletion removes the
selected manifest and its associated tags.

These operations have different
consequences.

```text
Untag:
Tag removed
Manifest retained
Other tags retained
Required blobs retained
```

```text
Delete manifest:
Manifest removed
Associated tags removed
Unreferenced blobs may become eligible for cleanup
```

Shared blobs required by other
manifests must remain available.

Physical storage reclamation may
not be immediate.

### 13.8. Remove the Stable Tag

```bash
az acr repository untag \
  --name acrdevopslab2026 \
  --image devops-go:stable
```

Parameter explanation:

- az acr repository untag removes a registry tag.
- --name selects the registry.
- --image selects the repository and tag.

The operation targeted only the
remote stable tag.

### 13.9. Validate Remaining Tags

```bash
az acr repository show-tags \
  --name acrdevopslab2026 \
  --repository devops-go \
  --output table
```

Observed result:

```text
Result
--------
1.0.0
```

The stable tag was removed.

The 1.0.0 tag remained available.

### 13.10. Validate the Manifest by Digest

```bash
docker buildx imagetools inspect "$ACR_IMAGE"
```

Observed result:

```text
Name:      acrdevopslab2026.azurecr.io/devops-go@sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
MediaType: application/vnd.docker.distribution.manifest.v2+json
Digest:    sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

The remote manifest remained accessible.

The digest did not change.

The test confirmed that removing
one tag did not delete the manifest.

### 13.11. Remove the Last Remaining Tag

The next operation removed the
remaining 1.0.0 tag.

```bash
az acr repository untag \
  --name acrdevopslab2026 \
  --image devops-go:1.0.0
```

The purpose was to create an
untagged manifest.

An untagged manifest exists in
the registry without an associated
human-readable tag.

### 13.12. Validate the Empty Tag List

```bash
az acr repository show-tags \
  --name acrdevopslab2026 \
  --repository devops-go \
  --output json
```

Observed result:

```json
[]
```

The repository no longer contained
any tags.

This did not prove that the
manifest had been deleted.

### 13.13. List Manifest Metadata

```bash
az acr manifest list-metadata \
  --registry acrdevopslab2026 \
  --name devops-go \
  --output json
```

The command retrieves manifest
metadata for the selected repository.

Unlike listing tags, this operation
can reveal manifests that no longer
have associated tags.

The command displayed the Azure CLI
preview warning and completed successfully.

### 13.14. Observed Untagged Manifest

```json
[
  {
    "architecture": "amd64",
    "changeableAttributes": {
      "deleteEnabled": true,
      "listEnabled": true,
      "readEnabled": true,
      "writeEnabled": true
    },
    "configMediaType": "application/vnd.docker.container.image.v1+json",
    "createdTime": "2026-12-03T09:50:36.5621297Z",
    "digest": "sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52",
    "imageSize": 12024030,
    "lastUpdateTime": "2026-12-03T09:50:36.6183482Z",
    "mediaType": "application/vnd.docker.distribution.manifest.v2+json",
    "os": "linux"
  }
]
```

The repository contained one
remaining manifest.

The manifest had no associated tags.

### 13.15. Additional Manifest Metadata Analysis

| Property | Observed value |
|---|---|
| architecture | amd64 |
| os | linux |
| imageSize | 12024030 |
| Manifest format | Docker Distribution Schema 2 |
| Configuration format | Docker image configuration V1 |
| Manifest digest | Unchanged |

The architecture and operating
system identified the image
platform as linux/amd64.

### 13.16. ACR Image Size Verification

The ACR metadata reported:

```text
imageSize: 12024030
```

The earlier raw manifest inspection
reported the following compressed
layer sizes:

```text
3,853,673
3,261,432
      925
       93
4,907,907
---------
12,024,030 bytes
```

The ACR imageSize value exactly
matched the combined size of the
five compressed filesystem layers.

In this specific observed example,
the imageSize value did not include
the separately reported configuration
and manifest sizes.

This result was verified for the
artifact examined in the lab.

It should not be generalized into
a complete registry billing model.

### 13.17. Validate Untagged Manifest Availability

```bash
docker buildx imagetools inspect "$ACR_IMAGE"
```

The command completed successfully.

The returned manifest digest remained:

```text
sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

This confirmed that the remote
manifest remained available even
after all tags were removed.

### 13.18. Untagged Manifest Architecture

```text
Tag 1.0.0: Removed

Tag stable: Removed

        Untagged Manifest
                |
                +-- Image Configuration
                |
                +-- Filesystem Layer 1
                +-- Filesystem Layer 2
                +-- Filesystem Layer 3
                +-- Filesystem Layer 4
                +-- Filesystem Layer 5
```

The manifest could still be
addressed directly through its digest.

### 13.19. Untagged Manifests in CI/CD

Consider a pipeline that repeatedly
publishes an image under the latest tag.

Illustrative lifecycle:

```text
Monday:
latest -> Manifest A

Tuesday:
latest -> Manifest B
          Manifest A becomes untagged

Wednesday:
latest -> Manifest C
          Manifest A remains untagged
          Manifest B becomes untagged
```

This assumes that each build
produces a different manifest
and that no additional tags
reference the previous manifests.

Repeated publishing can create
a growing collection of untagged
artifacts.

Potential operational consequences include:

- Increased storage usage
- Accumulation of obsolete artifacts
- Retention of outdated dependencies
- More complex artifact management
- Increased storage-related costs

### 13.20. Retention and Cleanup Policies

Organizations should define
artifact retention requirements.

A retention strategy may consider:

- Application release history
- Rollback requirements
- Deployment references
- Artifact age
- Security requirements
- Storage usage
- Regulatory obligations
- Registry service capabilities

An untagged manifest is not
necessarily unused.

A deployment may reference it
directly through its digest.

Deleting such a manifest can
break future deployments.

Automated cleanup should therefore
consider active deployment references
and required rollback artifacts.

Registry-native retention and
locking features depend on
supported service capabilities.

No automatic retention policy
or artifact lock was configured
during this lesson.

### 13.21. Delete the Manifest by Digest

The remaining manifest was
intentionally deleted from the
isolated lab registry.

```bash
az acr repository delete \
  --name acrdevopslab2026 \
  --image "devops-go@${ACR_DIGEST}"
```

The command selects the manifest
through its digest rather than a tag.

The target digest had been retrieved
and validated earlier.

The --yes parameter was intentionally
omitted to preserve interactive
confirmation.

### 13.22. Interactive Deletion Confirmation

Azure CLI displayed:

```text
This operation will delete the manifest 'sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52'.
Are you sure you want to continue? (y/n):
```

During the lab, the responses
ye and yes were not accepted
by the confirmation prompt.

The CLI repeated the question.

The response y was accepted.

The deletion then completed.

For automated workflows, the
--yes parameter can bypass the
interactive confirmation.

Automated destructive operations
should include appropriate target
validation and safeguards.

### 13.23. Validate Repository Deletion

```bash
az acr repository list \
  --name acrdevopslab2026 \
  --output json
```

Observed result:

```json
[]
```

The registry no longer returned
any repositories.

### 13.24. Validate Remote Manifest Unavailability

```bash
docker buildx imagetools inspect "$ACR_IMAGE"
```

Observed result:

```text
ERROR: acrdevopslab2026.azurecr.io/devops-go@sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52: not found
```

This error was the expected
result of the deletion test.

It confirmed that the previously
accessible remote manifest was
no longer available.

Remote inspection was used instead
of local image inspection.

A locally cached image can remain
available even after its remote
manifest has been deleted.

### 13.25. Validate Local Image Preservation

```bash
docker image ls devops-go

docker image ls acrdevopslab2026.azurecr.io/devops-go
```

All eight original image references
remained available.

The two local ACR references
also remained available:

```text
acrdevopslab2026.azurecr.io/devops-go:1.0.0
acrdevopslab2026.azurecr.io/devops-go:stable
```

Both still referenced:

```text
Image ID: 2784a6d29380
Disk usage: 24.5 MB
```

Deleting the remote manifest
did not delete local Docker images.

### 13.26. Local vs Remote Storage

The final state after manifest
deletion was:

```text
Azure Container Registry
    |
    +-- Registry still exists
    +-- No listed repositories
    +-- Target manifest unavailable

Local Docker Storage
    |
    +-- devops-go:production
    +-- ACR/devops-go:1.0.0
    +-- ACR/devops-go:stable
    +-- Seven other original images
```

Local Docker storage and remote
registry storage are independent
storage systems.

A remote deletion operation does
not automatically propagate into
local Docker storage.

### 13.27. Deletion Operation Comparison

| Command | Target | Effect |
|---|---|---|
| docker image rm | Local Docker storage | Removes local references or image content |
| az acr repository untag | Remote registry | Removes a tag reference |
| az acr repository delete | Remote registry | Deletes selected artifact content or repository according to arguments |
| az acr delete | Azure resource | Deletes the registry |
| az group delete | Azure resource group | Deletes the group and contained resources |

The selected arguments determine
the exact deletion scope.

Destructive operations must always
be evaluated according to their
target and expected consequences.

---

## 14. Lab 10 - Final Cleanup

### 14.1. Cleanup Objectives

The cleanup was designed to:

- Remove temporary Azure resources.
- Prevent further ACR service charges.
- Preserve existing Azure resource groups.
- Remove temporary local ACR references.
- Remove registry authentication credentials.
- Preserve all original Docker images.
- Preserve application source code.

### 14.2. Inspect Resource Group Contents

Before deleting the resource group,
its contents were inspected.

```bash
az resource list \
  --resource-group rg-docker-acr-lab \
  --query "[].{Name:name, Type:type, Location:location}" \
  --output table
```

The command lists resources within
the selected resource group.

The query selects resource names,
resource types and locations.

Observed result:

```text
Name              Type                                    Location
----------------  --------------------------------------  -----------
acrdevopslab2026  Microsoft.ContainerRegistry/registries  northeurope
```

The resource group contained only
the registry created for this lesson.

### 14.3. Delete the Temporary Resource Group

```bash
az group delete --name rg-docker-acr-lab
```

This command deletes the selected
resource group and its contained
resources.

The --yes parameter was omitted
to preserve interactive confirmation.

The --no-wait parameter was also
omitted so that the command would
wait for completion.

Observed confirmation:

```text
Are you sure you want to perform this operation? (y/n): y
```

The deletion completed successfully.

No other resource group was targeted.

### 14.4. Validate Resource Group Deletion

```bash
az group exists --name rg-docker-acr-lab
```

Observed result:

```text
false
```

The temporary resource group no
longer existed.

### 14.5. Validate Registry Deletion

```bash
az acr list \
  --query "[].{Name:name, ResourceGroup:resourceGroup, SKU:sku.name}" \
  --output json
```

Observed result:

```json
[]
```

No ACR resources were returned
from the active Azure subscription.

The registry created for the lesson
had been successfully removed.

### 14.6. Validate Existing Resource Groups

```bash
az group list \
  --query "[].{Name:name, Location:location}" \
  --output table
```

Observed result:

| Resource group | Location |
|---|---|
| rg-app-dev | westeurope |
| NetworkWatcherRG | northeurope |
| rg-terraform-state | northeurope |
| rg-github-oidc-lab | northeurope |
| AzureBackupRG_eastus_1 | eastus |

All five previously existing
resource groups remained present.

This confirmed that the cleanup
did not delete those resource groups.

The resources inside those groups
were not independently audited
during this lesson.

### 14.7. Azure Cost Considerations

Deleting the temporary registry
prevents future base service
charges associated with that resource.

Charges already incurred may
still appear in Azure billing.

The cleanup does not imply that
the entire Azure subscription
has no ongoing costs.

Other existing resources may
continue to generate charges.

Actual incurred lab costs were
not independently verified through
Azure Cost Management.

### 14.8. Validate Test Container Removal

```bash
docker ps -a --filter name=devops-go-acr-test
```

Observed result:

```text
CONTAINER ID   IMAGE   COMMAND   CREATED   STATUS   PORTS   NAMES
```

No matching container was returned.

The test container no longer existed.

### 14.9. Remove Local ACR References

```bash
docker image rm \
  acrdevopslab2026.azurecr.io/devops-go:1.0.0 \
  acrdevopslab2026.azurecr.io/devops-go:stable
```

Observed result:

```text
Untagged: acrdevopslab2026.azurecr.io/devops-go:1.0.0
Untagged: acrdevopslab2026.azurecr.io/devops-go:stable
Untagged: acrdevopslab2026.azurecr.io/devops-go@sha256:7156b61fbacff16f748c9a3e2194d387aa4dd3b4887e7a738b450b7aab0a4e52
```

Both temporary ACR tags were removed.

Docker also removed the associated
local repository digest reference.

A separate digest removal command
was not required.

The original production image
remained available through its
original local tag.

### 14.10. Why Force Removal Was Not Used

The cleanup intentionally avoided:

```text
docker image rm --force
docker image prune
docker system prune
```

These commands were not required
for the targeted cleanup.

Broad cleanup commands can remove
unrelated local artifacts.

The exact temporary image references
were selected instead.

### 14.11. Remove Registry Authentication Credentials

```bash
docker logout acrdevopslab2026.azurecr.io
```

Observed result:

```text
Removing login credentials for acrdevopslab2026.azurecr.io
```

The command removes locally stored
Docker authentication credentials
for the specified registry.

It does not log the user out of
the Azure CLI session.

It does not intentionally remove
credentials for unrelated registries.

### 14.12. Final Local Image Validation

```bash
docker image ls devops-go
```

All eight original images
remained available.

| Image | Image ID | Disk usage |
|---|---|---:|
| devops-go:hardened | ec540f0540e1 | 23.7 MB |
| devops-go:healthcheck | 97be6513c414 | 23.7 MB |
| devops-go:ignored | 2a068f33d297 | 327 MB |
| devops-go:multi | ac833194a637 | 15.3 MB |
| devops-go:patched | b276be2eb7a9 | 17.1 MB |
| devops-go:production | 2784a6d29380 | 24.5 MB |
| devops-go:secure | a2b106d42158 | 15.3 MB |
| devops-go:single | d87b92699efa | 327 MB |

The original production image
retained its image ID and
reported disk usage.

### 14.13. Validate ACR Reference Removal

```bash
docker image ls acrdevopslab2026.azurecr.io/devops-go
```

The command returned an empty
image listing.

The temporary ACR image references
had been removed successfully.

### 14.14. Final Container Validation

```bash
docker ps -a
```

The final container listing
contained one unrelated stopped
hello-world container.

```text
Container ID: a830124e0dc7
Image: hello-world
Name: sharp_euclid
Status: Exited (0)
```

The container was not associated
with the ACR lesson.

It was intentionally preserved.

No ACR test container remained.

### 14.15. Final Cleanup Summary

| Resource or artifact | Final state |
|---|---|
| Temporary Azure resource group | Deleted |
| Temporary Azure Container Registry | Deleted |
| Remote image manifest | Deleted |
| Remote image tags | Deleted |
| Local ACR tag 1.0.0 | Removed |
| Local ACR tag stable | Removed |
| Local ACR digest reference | Removed |
| Local ACR authentication credentials | Removed |
| ACR test container | Removed |
| Original eight Docker images | Preserved |
| Existing five Azure resource groups | Preserved |
| Existing hello-world container | Preserved |
| Application source code | Preserved |

---

## 15. Production and Enterprise Considerations

### 15.1. Registry Infrastructure

A production registry should be
designed according to application
and organizational requirements.

Important considerations include:

- Appropriate Azure region
- Service tier
- Registry availability requirements
- Network connectivity
- Private endpoint requirements
- Storage capacity
- Image publishing frequency
- Image retrieval frequency
- Disaster recovery requirements

The Basic SKU used in this lab
was selected for learning purposes.

It is not a universal recommendation
for production environments.

### 15.2. Identity and Access Management

Production registry access should
follow the principle of least privilege.

Different workloads may require
different access levels.

For example:

```text
Build Pipeline:
    Push and pull

Deployment Workload:
    Pull

Artifact Maintenance Identity:
    Controlled deletion

Infrastructure Administrator:
    Registry management
```

The exact Azure role definitions
must match the selected registry
permission mode.

The registry admin account should
remain disabled unless a justified
requirement exists.

### 15.3. CI/CD Integration

A typical automated container
publishing workflow may include:

```text
Git Push
   |
   v
GitHub Actions Workflow
   |
   v
Application Tests
   |
   v
Docker Image Build
   |
   v
Vulnerability Scan
   |
   v
Registry Authentication
   |
   v
Image Push
   |
   v
Digest Recording
   |
   v
Deployment
```

The workflow should stop or
require approval when defined
security or quality gates fail.

This lesson performed the registry
operations manually.

Automated image publishing through
GitHub Actions is the subject
of the next lesson.

### 15.4. Workload Identity Federation

Supported workload identity
federation mechanisms can reduce
the need for long-lived Azure
credentials in CI/CD pipelines.

GitHub Actions can use OpenID
Connect with appropriately
configured Azure identities.

The Azure identity must still
receive the required permissions.

Identity federation establishes
authentication.

It does not automatically grant
registry authorization.

OIDC-based registry publishing
was not implemented in this lesson.

### 15.5. Image Security

Private image storage does not
eliminate software vulnerabilities.

A production image workflow
should consider:

- Vulnerability scanning
- Dependency updates
- Minimal runtime images
- Non-root execution
- Image provenance
- Software Bill of Materials
- Artifact signing
- Deployment verification
- Secret management

The image used in this lesson
was previously hardened and scanned.

No new vulnerability scan,
signature or SBOM was generated
during the ACR lesson.

### 15.6. Network Security

A publicly reachable registry
endpoint can require authentication.

For stricter network isolation,
organizations may require private
endpoints and supported network
restrictions.

Private connectivity also requires
correct DNS resolution and routing.

The lab used public network access
with anonymous pull disabled.

Private networking was not
implemented or tested.

### 15.7. Artifact Retention

A production retention policy
must balance:

- Storage efficiency
- Deployment availability
- Rollback requirements
- Security requirements
- Compliance requirements

Artifacts referenced by active
or rollback deployments must not
be deleted without appropriate
validation.

Digest-pinned deployments require
retention of the referenced manifests.

### 15.8. Artifact Immutability

Digest references identify
specific manifest content.

Tag locking and publishing
policies can help prevent
unintended tag reassignment.

Content identity and artifact
availability remain separate
properties.

An immutable content identifier
does not prevent deletion of
the referenced artifact.

### 15.9. Monitoring and Auditing

Production registry operations
may require monitoring of:

- Authentication failures
- Authorization failures
- Image publishing activity
- Image retrieval activity
- Artifact deletion
- Storage utilization
- Service availability
- Network connectivity
- Unexpected cost increases

Monitoring and diagnostic
configuration were not implemented
during this temporary lab.

### 15.10. Infrastructure as Code

The registry was provisioned
manually using Azure CLI.

In a production environment,
registry infrastructure can be
managed through Infrastructure
as Code.

Examples include:

- Terraform
- Azure Bicep
- Azure Resource Manager templates

Infrastructure as Code can improve:

- Deployment repeatability
- Configuration review
- Change tracking
- Environment consistency
- Controlled infrastructure updates

The existing Terraform environments
were not modified during this lesson.

---

## 16. Command Reference

### 16.1. Azure Environment Commands

| Command | Purpose |
|---|---|
| az version | Display Azure CLI version |
| az account show | Inspect active Azure subscription |
| az group list | List resource groups |
| az group create | Create a resource group |
| az group exists | Check resource group existence |
| az group delete | Delete a resource group |
| az resource list | List Azure resources |

### 16.2. ACR Management Commands

| Command | Purpose |
|---|---|
| az acr list | List container registries |
| az acr check-name | Check registry name availability |
| az acr create | Provision a registry |
| az acr show | Inspect registry configuration |
| az acr login | Authenticate Docker to ACR |
| az acr repository list | List registry repositories |
| az acr repository show-tags | List repository tags |
| az acr repository untag | Remove a remote tag |
| az acr repository delete | Delete selected registry artifacts |
| az acr manifest show-metadata | Inspect manifest metadata |
| az acr manifest list-metadata | List repository manifests |

### 16.3. Azure Identity Commands

| Command | Purpose |
|---|---|
| az ad signed-in-user show | Inspect current Entra user |
| az role assignment list | Inspect Azure role assignments |

### 16.4. Docker Commands

| Command | Purpose |
|---|---|
| docker image ls | List local images |
| docker tag | Create an additional image reference |
| docker push | Publish an image |
| docker pull | Retrieve an image |
| docker image inspect | Inspect local image metadata |
| docker buildx imagetools inspect | Inspect remote image metadata |
| docker image rm | Remove local image references or images |
| docker run | Create and start a container |
| docker ps | List containers |
| docker logs | Inspect container logs |
| docker exec | Execute a command inside a container |
| docker stop | Stop a running container |
| docker rm | Remove a container |
| docker logout | Remove registry authentication credentials |

### 16.5. Bash and Python Commands

| Command or syntax | Purpose |
|---|---|
| cd | Change the working directory |
| echo | Display text or variable values |
| VARIABLE=value | Assign a Bash variable |
| $(command) | Capture command output |
| ${VARIABLE} | Expand a variable within a string |
| "$VARIABLE" | Expand a variable while preserving argument boundaries |
| Pipe operator | Pass standard output to another command |
| python3 -m json.tool | Parse and format JSON |

### 16.6. Azure CLI Output Formats

The lesson used several Azure CLI
output formats.

| Format | Purpose |
|---|---|
| table | Human-readable tabular output |
| json | Structured data inspection |
| tsv | Plain values suitable for shell variables |

The --query parameter applies
JMESPath filtering and projection.

It can reduce output to the
properties required by the
current operation.

---

## 17. Observed Troubleshooting Summary

### 17.1. Regional Registry Deployment Restriction

Observed error:

```text
RequestDisallowedByAzure
```

The initial West Europe deployment
was rejected by Azure.

The registry was successfully
deployed in North Europe.

The resource group remained
located in West Europe.

### 17.2. Azure CLI Preview Warning

Observed warning:

```text
Command group 'acr manifest' is in preview and under development.
```

The manifest commands completed
successfully despite the warning.

The warning identified the
support status of the command group.

It was not a registry operation failure.

### 17.3. Invalid Docker Image Reference

Observed error:

```text
invalid reference format
```

The ACR_DIGEST variable contained
the correct manifest digest.

The ACR_IMAGE variable was empty
because its assignment had been skipped.

Constructing the complete image
reference resolved the problem.

### 17.4. Interactive Deletion Confirmation

The Azure CLI manifest deletion
prompt required y or n.

The responses ye and yes were
not accepted during the lab.

The response y allowed the
operation to continue.

### 17.5. Expected Remote Manifest Error

Observed error:

```text
not found
```

This occurred after intentional
manifest deletion.

The error confirmed that the
remote manifest was no longer
available.

It was an expected validation
result rather than an unresolved
registry failure.

---

## 18. Key Technical Conclusions

Azure Container Registry is a
managed artifact storage and
distribution service.

It does not execute application
containers.

Azure authentication establishes
identity.

Azure authorization determines
permitted operations.

Public network accessibility does
not imply anonymous registry access.

Registry names and login servers
identify remote publishing targets.

Docker tagging creates additional
references without rebuilding
the underlying application image.

A manifest references image
configuration and filesystem layers.

The image configuration digest
and manifest digest identify
different objects.

Compressed registry layer sizes
and local Docker disk usage
represent different measurements.

Multiple tags can reference the
same manifest.

Tags can be mutable.

Digest references identify specific
manifest content.

A digest reference does not
guarantee permanent artifact availability.

Removing a tag does not necessarily
delete its manifest.

A manifest can remain accessible
without any associated tags.

Deleting a remote manifest does
not delete locally cached images.

Registry cleanup and local Docker
cleanup are separate operations.

Deleting stored artifacts does
not eliminate the base service
cost of an active registry.

Destructive operations should be
preceded and followed by explicit
validation.

---

## 19. Lesson Completion

Lesson 9 - Azure Container Registry (ACR)

Completion date:

```text
December 3, 2026
```

Practical labs completed:

- [x] Environment validation
- [x] Azure Container Registry provisioning
- [x] Registry authentication
- [x] Azure RBAC inspection
- [x] Docker image tagging
- [x] Docker image publishing
- [x] Repository and tag inspection
- [x] Manifest and filesystem layer analysis
- [x] Image retrieval
- [x] Application runtime validation
- [x] Digest-based image retrieval
- [x] Multiple tag management
- [x] Untagged manifest validation
- [x] Manifest deletion
- [x] Azure resource cleanup
- [x] Local Docker cleanup
- [x] Registry credential cleanup
- [x] Final resource and image validation

Final environment state:

- All temporary ACR resources were removed.
- All temporary local ACR references were removed.
- All eight original Docker images were preserved.
- All five previously existing Azure resource groups remained present.
- The original application source code was preserved.
- The unrelated stopped hello-world container was preserved.

The lesson successfully demonstrated the complete manual
container image lifecycle using Azure Container Registry.

The next lesson will integrate container image building,
security validation and registry publishing into an
automated GitHub Actions workflow.

Next lesson:

Lesson 10 - Docker CI/CD with GitHub Actions
