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


---

# Lesson 10 - Docker CI/CD with GitHub Actions

## 1. Lesson Overview

This lesson integrates the Docker concepts developed throughout
the previous nine lessons into an automated container delivery
pipeline using GitHub Actions and Microsoft Azure.

The objective is to automate the process of testing application
source code, building a production Docker image, validating its
runtime behavior, scanning it for vulnerabilities, versioning it,
and publishing it to Azure Container Registry.

The pipeline uses separate Continuous Integration and Continuous
Delivery jobs.

The production image is built once, tested, scanned, exported,
transferred between runners, validated, and published without
rebuilding it in the delivery job.

Authentication to Microsoft Azure is implemented using OpenID
Connect (OIDC), without storing a long-lived Azure client secret
in GitHub.

The lesson was implemented and validated during December 2026.

## 2. Learning Objectives

The practical objectives of this lesson are:

- Understand Continuous Integration.
- Understand Continuous Delivery.
- Distinguish Continuous Delivery from Continuous Deployment.
- Understand GitHub Actions workflows, jobs, steps and runners.
- Configure workflow event triggers and path filters.
- Implement automated Go unit tests.
- Build a production Docker image automatically.
- Inspect Docker image configuration.
- Perform container runtime smoke testing.
- Implement a vulnerability scanning security gate.
- Remediate vulnerabilities detected during CI execution.
- Version Docker images using Git commit SHA values.
- Understand Docker image export and import operations.
- Understand Docker image archives and OCI metadata.
- Generate and validate SHA256 checksums.
- Transfer Docker images between independent GitHub runners.
- Validate Docker image identity after artifact transfer.
- Provision Azure Container Registry.
- Configure a dedicated Microsoft Entra application identity.
- Configure Azure RBAC using least privilege.
- Configure GitHub Actions authentication using OIDC.
- Publish a validated Docker image automatically.
- Verify registry tags and digests.
- Validate successful and unsuccessful pipeline execution.
- Remove temporary Azure resources and identities safely.
- Preserve existing Terraform and Azure infrastructure.

## 3. Continuous Integration and Continuous Delivery

### 3.1. Continuous Integration

Continuous Integration (CI) is the practice of integrating
application changes into a shared source code repository and
automatically validating those changes.

A CI pipeline provides feedback about whether the application
can be tested, built and executed successfully.

In a container-based application, Continuous Integration may
include:

- Source code checkout.
- Unit testing.
- Dependency validation.
- Docker image building.
- Docker image configuration inspection.
- Container runtime testing.
- Vulnerability scanning.
- Image versioning.
- Artifact generation.

Continuous Integration reduces the risk of discovering application
or infrastructure problems late in the delivery process.

In this lesson, CI is implemented as a dedicated GitHub Actions job.

The CI job does not require Azure authentication.

Its primary responsibility is to produce a validated Docker image.

### 3.2. Continuous Delivery

Continuous Delivery extends Continuous Integration by preparing
validated software artifacts for subsequent deployment.

A Continuous Delivery pipeline may:

- Retrieve a validated artifact.
- Verify artifact integrity.
- Authenticate to an artifact registry.
- Publish a versioned artifact.
- Prepare the artifact for deployment.
- Require approval before deploying to production.

In this lesson, the delivery process ends when the validated Docker
image is successfully published to Azure Container Registry.

The image becomes available for future deployment to a container
runtime or Kubernetes cluster.

### 3.3. Continuous Deployment

Continuous Deployment automatically deploys validated changes
to a target runtime environment without requiring a separate
manual deployment decision.

Examples of deployment targets include:

- Azure Kubernetes Service.
- Azure Container Apps.
- Azure App Service.
- Kubernetes clusters.
- Virtual machines running containers.

Publishing an image to a container registry does not automatically
start a running application.

Azure Container Registry stores and distributes container images.
It is not the application runtime.

Therefore, the pipeline implemented in this lesson represents
Continuous Integration and Continuous Delivery.

It does not implement Continuous Deployment.

Application deployment will be addressed in subsequent Kubernetes
and Azure Kubernetes Service lessons.

### 3.4. CI/CD Comparison

| Capability | CI | Continuous Delivery | Continuous Deployment |
|---|---|---|---|
| Automated application testing | Yes | Included | Included |
| Automated application building | Yes | Included | Included |
| Security validation | Supported | Included | Included |
| Artifact generation | Supported | Yes | Yes |
| Registry publishing | Optional | Yes in this lesson | Usually |
| Deployment preparation | Optional | Yes | Yes |
| Automatic runtime deployment | No | Not required | Yes |

## 4. Pipeline Architecture

### 4.1. High-Level Architecture

The implemented architecture consists of:

1. Developer workstation.
2. Git source code repository.
3. GitHub Actions workflow.
4. Continuous Integration runner.
5. GitHub Actions artifact storage.
6. Continuous Delivery runner.
7. Microsoft Entra ID.
8. Azure Container Registry.

The application source code and pipeline configuration are
maintained in the same Git repository.

Repository:

    azure-learning-labs

Application directory:

    docker/multistage-lab/

Workflow directory:

    .github/workflows/

Production Dockerfile:

    docker/multistage-lab/Dockerfile.production

Main CI/CD workflow:

    .github/workflows/docker-ci-cd.yml

Dedicated OIDC validation workflow:

    .github/workflows/docker-oidc-test.yml

### 4.2. Pipeline Execution Flow

```mermaid
flowchart TD
    A[Developer workstation] --> B[GitHub repository]
    B --> C[Continuous Integration]
    C --> D[Run Go unit tests]
    D --> E[Build production Docker image]
    E --> F[Inspect Docker image]
    F --> G[Run container smoke test]
    G --> H[Trivy vulnerability scan]
    H --> I[Git SHA image versioning]
    I --> J{Push to main?}
    J -->|No| K[Complete CI without publishing]
    J -->|Yes| L[Export Docker image]
    L --> M[Generate checksum and image ID]
    M --> N[Upload GitHub artifact]
    N --> O[Continuous Delivery]
    O --> P[Download artifact]
    P --> Q[Validate checksum]
    Q --> R[Load Docker image]
    R --> S[Validate image identity]
    S --> T[Azure OIDC authentication]
    T --> U[ACR authentication]
    U --> V[Publish Docker image]
    V --> W[Azure Container Registry]
```

The delivery job is permitted to execute only after successful
completion of the CI job and only for a push event targeting the
main branch.

A failure in a required CI step prevents subsequent ordinary
success-dependent CI steps from executing.

The delivery job also depends on successful CI completion.

### 4.3. Separation of Responsibilities

The Continuous Integration job is responsible for:

- Application testing.
- Production image building.
- Image inspection.
- Runtime validation.
- Vulnerability scanning.
- Image versioning.
- Image export.
- Artifact uploading.

The Continuous Delivery job is responsible for:

- Artifact downloading.
- Artifact integrity validation.
- Docker image loading.
- Image identity validation.
- Azure authentication.
- Registry authentication.
- Registry publishing.

This separation improves the logical organization of the pipeline.

It also allows Azure authentication permissions to be restricted
to the delivery job instead of granting them to the entire workflow.

The separation does not, by itself, guarantee complete security
isolation against malicious workflow modifications.

Repository permissions, branch protection, workflow review and
identity trust configuration remain important security controls.

## 5. GitHub Actions Architecture

### 5.1. Workflow

A workflow is an automated process defined using a YAML file.

GitHub Actions workflow files are stored in:

    .github/workflows/

A workflow defines:

- Its name.
- Triggering events.
- Permissions.
- Jobs.
- Execution environments.
- Steps.
- Dependencies.
- Conditional execution rules.

The workflow implemented in this lesson is named:

    Docker CI/CD Pipeline

### 5.2. Job

A job is a collection of steps executed on a runner.

The implemented workflow contains two jobs:

    ci
    cd

Their display names are:

    Continuous Integration
    Continuous Delivery

The delivery job declares:

```yaml
needs: ci
```

This creates a dependency on the CI job.

Without this dependency, independent jobs could execute in parallel.

The delivery job must not publish an image before its corresponding
CI validation has completed successfully.

### 5.3. Step

A step is an individual operation within a job.

A step can execute shell commands:

```yaml
- name: Display information
  run: echo "Example"
```

A step can also invoke a reusable GitHub Action:

```yaml
- name: Checkout source code
  uses: actions/checkout@v6
```

Steps within the same job normally execute sequentially.

By default, ordinary subsequent steps do not execute after a
previous required step fails.

Cleanup and explicitly conditional steps may behave differently.

### 5.4. Runner

A runner is the execution environment responsible for running
the steps of a GitHub Actions job.

This lesson uses GitHub-hosted Ubuntu runners:

```yaml
runs-on: ubuntu-latest
```

The developer workstation does not execute the GitHub-hosted
workflow jobs.

The local workstation is used to:

- Modify application files.
- Modify workflow files.
- Execute local validation commands.
- Commit changes.
- Push changes.
- Inspect Azure resources.
- Perform cleanup.

GitHub-hosted runners execute the automated pipeline.

The ubuntu-latest label is maintained by GitHub and may refer
to a different Ubuntu runner image in the future.

It does not pin the execution environment to an immutable
operating system image.

### 5.5. Independent Job Environments

The CI and CD jobs execute on separate GitHub-hosted runners.

Each runner has its own:

- Filesystem.
- Temporary directories.
- Docker engine.
- Local Docker image storage.
- Processes.
- Authentication context.

A Docker image built on the CI runner is not automatically
available on the CD runner.

The following command creates a Docker image in the Docker
engine of the runner executing it:

```bash
docker build --tag devops-go:ci .
```

This command is an illustrative example.

It is not the complete production build command used in the
implemented workflow.

The image must be explicitly transferred if another runner
needs to use it.

The implemented solution uses:

```text
CI runner
    |
    | docker save
    v
Docker image TAR archive
    |
    | GitHub artifact upload
    v
GitHub Actions artifact storage
    |
    | GitHub artifact download
    v
CD runner
    |
    | docker load
    v
Validated Docker image
```

The delivery job does not rebuild the application.

It loads the image produced by the CI job.

This implements a build-once delivery approach.

### 5.6. Build Once, Promote the Same Artifact

Rebuilding an image in a delivery job may produce a different
artifact from the one previously tested.

Potential sources of differences include:

- Updated base image tags.
- Updated operating system packages.
- Changed dependency repositories.
- Different build environments.
- Build timestamps.
- Changed build tooling.

The implemented pipeline avoids rebuilding between CI and CD.

Instead, the tested image is transferred as an artifact.

This improves confidence that the delivered image corresponds
to the image validated during CI.

It does not guarantee that separate pipeline executions produce
byte-identical images.

The production Dockerfile uses versioned base image tags and
an operating system package upgrade operation.

Those inputs can change between builds.

Fully reproducible builds require additional controls.

## 6. Workflow Triggers and Execution Conditions

### 6.1. Workflow Trigger Configuration

The workflow supports three event types:

```yaml
on:
  workflow_dispatch:

  push:
    branches:
      - main
    paths:
      - 'docker/multistage-lab/**'
      - '.github/workflows/docker-ci-cd.yml'

  pull_request:
    branches:
      - main
    paths:
      - 'docker/multistage-lab/**'
      - '.github/workflows/docker-ci-cd.yml'
```

### 6.2. Push Trigger

The push trigger executes the workflow when a push targets
the main branch and matches the configured path filters.

Relevant changes include:

- Application source code.
- Application unit tests.
- Dockerfiles.
- Files within the application directory.
- The Docker CI/CD workflow itself.

The branch and path conditions must both be satisfied.

A documentation-only change to docker/README.md does not match
the configured Docker CI/CD path filters.

Other workflows in the repository may have different triggers.

### 6.3. Pull Request Trigger

The pull_request trigger executes the workflow for relevant
pull requests targeting the main branch.

This allows application changes to be validated before merging.

The CI job can test proposed changes without publishing them
to Azure Container Registry.

The workflow does not itself enforce branch protection.

Preventing a failed pull request from being merged requires
appropriate repository rules or required status checks.

Branch protection enforcement was not separately implemented
or validated as part of this lesson.

### 6.4. Manual Workflow Execution

The workflow_dispatch trigger permits manual workflow execution
through GitHub Actions.

This is useful for:

- Repeating CI validation.
- Checking application build behavior.
- Running a new vulnerability scan.
- Troubleshooting pipeline execution.

The manual execution does not publish an image to Azure Container
Registry in the implemented workflow.

This behavior was practically validated later in the lesson.

### 6.5. Delivery Execution Condition

The delivery job uses:

```yaml
cd:
  name: Continuous Delivery
  needs: ci
  if: github.event_name == 'push' && github.ref == 'refs/heads/main'
  runs-on: ubuntu-latest
```

The conditions have the following meanings:

- needs: ci establishes the CI job dependency.
- github.event_name identifies the triggering event.
- github.ref identifies the relevant Git reference.
- refs/heads/main identifies the main branch.
- The logical AND operator requires both explicit conditions
  to be true.

GitHub Actions also applies the normal successful-dependency
requirement when evaluating this job condition.

The resulting behavior is:

| Event | CI | CD |
|---|---|---|
| Relevant successful push to main | Runs | Runs |
| Relevant failed push to main | Fails | Skipped |
| Relevant pull request to main | Runs | Skipped |
| Manual workflow execution | Runs | Skipped |
| Push to unrelated feature branch | Not triggered by push rule | Not triggered |
| README-only push to main | Not triggered by path rule | Not triggered |

The failed-main-push scenario follows from the workflow
configuration.

It was not intentionally reproduced on the main branch.

A controlled CI failure was instead validated using a dedicated
test branch and pull request.

### 6.6. Artifact Export Conditions

The artifact export and upload steps use the same event and
branch condition:

```yaml
if: github.event_name == 'push' && github.ref == 'refs/heads/main'
```

This avoids generating and storing delivery artifacts for
ordinary pull request and manual CI validation runs.

The delivery job therefore retrieves an artifact only from
an eligible successful CI execution.

## 7. GitHub Actions Permissions

### 7.1. Workflow-Level Permissions

The workflow defines:

```yaml
permissions:
  contents: read
```

This provides the workflow with read access to repository
contents through the GitHub-provided token.

The CI job does not require repository write access.

The CI job does not receive explicit OIDC token permission.

### 7.2. Delivery Job Permissions

The delivery job defines:

```yaml
permissions:
  contents: read
  id-token: write
```

The id-token permission allows the job to request an OIDC
identity token from GitHub.

It does not directly grant Azure resource permissions.

Azure access requires additional configuration:

- A Microsoft Entra application identity.
- A corresponding Service Principal.
- A matching Federated Credential.
- Successful token exchange.
- Appropriate Azure RBAC permissions.

The permission to request an OIDC token and the permission
to access Azure resources are separate concepts.

### 7.3. Least Privilege

The principle of least privilege means granting an identity
only the permissions required to perform its intended task.

The pipeline follows this principle by:

- Restricting repository permissions.
- Granting OIDC token permission to the delivery job.
- Using a dedicated Docker application identity.
- Assigning AcrPush at the registry resource scope.
- Avoiding reuse of the Terraform deployment identity.
- Avoiding a long-lived Azure client secret.

Additional production hardening could include:

- Protected deployment environments.
- Required workflow reviews.
- Immutable action commit references.
- Restricted identity trust policies.
- Image signing.
- Artifact provenance verification.
- Registry tag immutability policies.

These additional controls were not all implemented in this lab.

## 8. Initial Environment Validation

### 8.1. Repository Validation

The initial repository validation was performed using:

```bash
cd ~/workspace/azure-learning-labs

git status

git log -5 --oneline

ls -l .github/workflows/

ls -la docker/multistage-lab/
```

Command explanations:

- cd changes the current working directory to the repository.
- git status displays the current branch and working tree state.
- git log displays recent commit history.
- --oneline presents each commit using a compact format.
- ls -l displays files using a detailed listing.
- ls -la also includes hidden files.

The initial validation established that the existing repository
and Docker application files were available.

### 8.2. Existing GitHub Actions Workflows

The repository already contained workflows from previous
Azure and Terraform lessons.

These included:

- azure-oidc.yml
- hello-world.yml
- terraform-ci.yml
- terraform-deploy.yml
- terraform-pr.yml
- terraform-reusable-plan.yml

The existing workflows were preserved.

The Docker CI/CD implementation was introduced through
dedicated workflow files.

This avoided modifying unrelated Terraform automation.

### 8.3. Existing Docker Application

The Docker application directory contained files developed
during the previous Docker lessons.

The existing files included:

- .dockerignore
- Dockerfile.single
- Dockerfile.multi
- Dockerfile.secure
- Dockerfile.patched
- Dockerfile.healthcheck
- Dockerfile.hardened
- Dockerfile.production
- compose.production.yaml
- go.mod
- main.go

The ignored debug.log file was also present locally.

The production Dockerfile was selected as the build definition
for the CI/CD pipeline.

The application was subsequently extended with automated
unit tests.

The Docker image variants from earlier lessons were preserved.

### 8.4. Existing Local Docker Images

The existing local devops-go image variants were:

| Image tag | Image ID | Reported disk usage |
|---|---|---|
| hardened | ec540f0540e1 | 23.7 MB |
| healthcheck | 97be6513c414 | 23.7 MB |
| ignored | 2a068f33d297 | 327 MB |
| multi | ac833194a637 | 15.3 MB |
| patched | b276be2eb7a9 | 17.1 MB |
| production | 2784a6d29380 | 24.5 MB |
| secure | a2b106d42158 | 15.3 MB |
| single | d87b92699efa | 327 MB |

The locally available production image was built during an
earlier Docker lesson.

It was used for local Docker archive exercises.

It was not treated as the newly built GitHub Actions image.

The CI workflow built a new production image from the
checked-out application source code.

### 8.5. Existing Containers

The local Docker environment contained an unrelated stopped
hello-world container.

Its container ID was:

    a830124e0dc7

Its container name was:

    sharp_euclid

The container was not part of the CI/CD lab.

It was preserved throughout the lesson.

### 8.6. Environment Preservation Strategy

The Docker CI/CD lesson introduced temporary Azure resources
and a dedicated application identity.

The existing Azure and Terraform resources were not intended
to be modified.

The preservation strategy consisted of:

- Inspecting existing resources before provisioning.
- Creating a dedicated Docker resource group.
- Creating a dedicated Azure Container Registry.
- Creating a dedicated Docker application identity.
- Assigning registry-scoped permissions.
- Using dedicated GitHub repository variables.
- Keeping Docker workflows separate from Terraform workflows.
- Removing only resources introduced by this lesson.
- Performing final environment verification.

This strategy reduced the risk of affecting previously
completed Azure and Terraform labs.


## 9. Azure Infrastructure and Identity Architecture

### 9.1. Infrastructure Requirements

The Docker CI/CD pipeline requires a container registry
capable of storing and distributing production Docker images.

Azure Container Registry was selected as the destination
for the validated container images.

The Azure infrastructure introduced during this lesson
consisted of:

- A dedicated Azure Resource Group.
- A Basic Azure Container Registry.
- A Microsoft Entra App Registration.
- A corresponding Service Principal.
- A registry-scoped AcrPush role assignment.
- A GitHub Actions Federated Credential.

The GitHub repository configuration additionally required:

- Three dedicated repository variables.
- A dedicated OIDC authentication validation workflow.
- A dedicated Docker CI/CD workflow.

The infrastructure was provisioned manually using Azure CLI.

Terraform-based provisioning of this infrastructure was not
implemented as part of this Docker lesson.

### 9.2. Infrastructure Architecture

```mermaid
flowchart TD
    A[GitHub Actions CD Runner]
    B[GitHub OIDC Token]
    C[Microsoft Entra ID]
    D[Federated Credential]
    E[App Registration]
    F[Service Principal]
    G[Azure Access Token]
    H[Azure RBAC]
    I[AcrPush Role]
    J[Azure Container Registry]

    A --> B
    B --> C
    C --> D
    D --> E
    E --> F
    C --> G
    G --> A
    F --> H
    H --> I
    I --> J
    A -->|Authenticated image push| J
```

The diagram represents the logical authentication and
authorization relationships.

The App Registration defines the application identity.

The Federated Credential defines which external identity
tokens Microsoft Entra ID can trust for that application.

The Service Principal represents the application identity
within the Microsoft Entra tenant.

Azure RBAC determines which Azure resources the identity
is authorized to access.

Azure Container Registry stores the resulting Docker images.

### 9.3. Resource Naming

The following names were used:

| Component | Name |
|---|---|
| Resource Group | rg-docker-cicd-lab |
| Azure Container Registry | acrdockercicdlab2026 |
| Registry login server | acrdockercicdlab2026.azurecr.io |
| App Registration | github-actions-docker-oidc |
| Federated Credential | github-docker-main-oidc |
| Docker repository | devops-go |
| Azure region | North Europe |
| ACR SKU | Basic |
| Azure RBAC role | AcrPush |

The dedicated naming convention made it possible to distinguish
Docker CI/CD resources from existing Terraform resources.

This distinction was particularly important during cleanup.

## 10. Existing Azure Environment Validation

### 10.1. Azure Subscription Validation

Before creating new resources, the active Azure subscription
was inspected.

```bash
az account show \
  --query "{Subscription:name, State:state, IsDefault:isDefault}" \
  --output table
```

Command explanation:

- az invokes Azure CLI.
- account show retrieves the active Azure account context.
- --query applies a JMESPath query to the returned data.
- Subscription:name selects the subscription display name.
- State:state selects the subscription state.
- IsDefault:isDefault identifies the default subscription.
- --output table displays the selected properties in a table.

Observed result:

```text
Subscription          State    IsDefault
--------------------  -------  -----------
Azure subscription 1  Enabled  True
```

The subscription was enabled and selected as the default
Azure CLI subscription.

This validation was important because Azure CLI resource
creation commands normally operate against the currently
selected subscription.

### 10.2. Existing Resource Group Inventory

The existing resource groups were inspected before creating
the Docker CI/CD resource group.

```bash
az group list \
  --query "[].{Name:name,Location:location}" \
  --output table
```

Command explanation:

- az group list retrieves resource groups from the active
  subscription.
- [] iterates through the returned resource group objects.
- Name:name selects each resource group name.
- Location:location selects each resource group location.

Observed baseline:

```text
Name                    Location
----------------------  -----------
rg-app-dev              westeurope
NetworkWatcherRG        northeurope
rg-terraform-state      northeurope
rg-github-oidc-lab      northeurope
AzureBackupRG_eastus_1  eastus
```

These five resource groups existed before the Docker CI/CD lab.

They were excluded from the Docker cleanup process.

The same inventory was retrieved again after cleanup to verify
that all five resource groups remained present.

### 10.3. Existing Container Registry Inventory

The existing Azure Container Registries were inspected.

```bash
az acr list \
  --query "[].{Name:name,ResourceGroup:resourceGroup}" \
  --output json
```

Observed result:

```json
[]
```

No Azure Container Registry was present in the active
subscription at the time of this validation.

The temporary registry from the previous Docker lesson
had already been removed.

### 10.4. Existing GitHub OIDC Configuration

The existing Azure OIDC workflow was inspected.

```bash
cat .github/workflows/azure-oidc.yml
```

The workflow already demonstrated GitHub Actions authentication
to Azure using OpenID Connect.

Its configuration included:

- Manual workflow execution.
- Repository content read permission.
- OIDC token request permission.
- Azure authentication using azure/login.
- Azure account inspection.
- Access to the existing GitHub OIDC lab resource group.

This workflow was preserved.

It provided a working reference for the new Docker
authentication configuration.

However, its existing application identity was not reused
for Docker registry publishing.

## 11. Existing Terraform Identity Inspection

### 11.1. Reason for Identity Inspection

The repository already contained Azure automation implemented
during the Terraform and GitHub Actions lessons.

Before creating another identity, the existing identity
configuration was inspected.

The purpose was to understand:

- Which application identity already existed.
- Which Service Principal represented that application.
- Which GitHub identities it trusted.
- Which Azure permissions it possessed.
- Whether it should be reused for Docker automation.

The final decision was to create a separate Docker identity.

### 11.2. Application Client ID

The existing Terraform application was identified using
its Application Client ID.

```bash
EXISTING_CLIENT_ID="e0a670f6-2928-49a3-8532-aff461e897b8"
```

This command assigns a string value to a Bash variable.

The variable can subsequently be referenced using:

```bash
echo "$EXISTING_CLIENT_ID"
```

The Application Client ID identifies the application.

It is not a client secret.

Application identifiers are required during authentication,
but possession of an identifier alone does not provide
authenticated access to Azure.

### 11.3. App Registration Inspection

The existing App Registration was inspected.

```bash
az ad app show \
  --id "$EXISTING_CLIENT_ID" \
  --query "{Name:displayName,ClientId:appId,ObjectId:id,Audience:signInAudience}" \
  --output json
```

Command explanation:

- az ad app show retrieves an application object from
  Microsoft Entra ID.
- --id identifies the application.
- displayName contains its human-readable name.
- appId contains its Application Client ID.
- id contains the application object's Object ID.
- signInAudience describes the supported account audience.

The existing application was identified as:

```text
Display name: github-actions-terraform-oidc
Sign-in audience: AzureADMyOrg
```

AzureADMyOrg identifies a single-tenant application
configuration.

### 11.4. App Registration and Service Principal

An App Registration and a Service Principal are related,
but they are not the same directory object.

The App Registration defines the application identity.

It may contain:

- Application Client ID.
- Application configuration.
- Supported account types.
- Authentication configuration.
- Federated identity credentials.

The Service Principal represents the application within
a Microsoft Entra tenant.

It is the security principal to which Azure RBAC permissions
can be assigned.

Conceptually:

```text
App Registration
    |
    | Application definition
    |
    v
Service Principal
    |
    | Azure RBAC role assignment
    |
    v
Azure resource
```

The Application Client ID is shared as the application
identifier associated with both objects.

The App Registration and Service Principal have different
Object IDs.

### 11.5. Service Principal Inspection

The existing Service Principal was inspected.

```bash
az ad sp show \
  --id "$EXISTING_CLIENT_ID" \
  --query "{Name:displayName,ClientId:appId,ObjectId:id,Enabled:accountEnabled,Type:servicePrincipalType}" \
  --output json
```

Command explanation:

- az ad sp show retrieves a Service Principal.
- --id identifies the Service Principal using an accepted
  application or object identifier.
- accountEnabled indicates whether the principal is enabled.
- servicePrincipalType identifies its principal type.

The existing Service Principal was enabled.

Its Service Principal type was Application.

### 11.6. Service Principal Object ID Retrieval

The Service Principal Object ID was retrieved dynamically.

```bash
EXISTING_SP_OBJECT_ID=$(az ad sp show \
  --id "$EXISTING_CLIENT_ID" \
  --query id \
  --output tsv)
```

Command explanation:

- $(...) performs Bash command substitution.
- The Azure CLI command executes first.
- --query id extracts the Service Principal Object ID.
- --output tsv returns a plain tab-separated value.
- The returned identifier is assigned to the Bash variable.

The value can be inspected using:

```bash
echo "$EXISTING_SP_OBJECT_ID"
```

This avoids manually copying the Service Principal Object ID
into every subsequent Azure CLI command.

The Object ID identifies the specific directory object.

It is particularly useful when creating or inspecting
Azure RBAC role assignments.

### 11.7. Identity Identifier Comparison

| Identifier | Purpose |
|---|---|
| Application Client ID | Identifies the application during authentication |
| App Registration Object ID | Identifies the application directory object |
| Service Principal Object ID | Identifies the security principal in the tenant |
| Tenant ID | Identifies the Microsoft Entra tenant |
| Subscription ID | Identifies the Azure subscription |

These identifiers are not interchangeable in every command.

The expected identifier depends on the Azure CLI operation
and the underlying Azure or Microsoft Graph API.

## 12. Existing Terraform RBAC Permissions

### 12.1. Role Assignment Inspection

The existing Terraform Service Principal role assignments
were inspected.

```bash
az role assignment list \
  --assignee "$EXISTING_SP_OBJECT_ID" \
  --all \
  --include-inherited \
  --query "[].{Role:roleDefinitionName,Scope:scope,PrincipalType:principalType}" \
  --output table
```

Command explanation:

- az role assignment list retrieves Azure RBAC assignments.
- --assignee selects the relevant identity.
- --all includes assignments throughout the active
  subscription rather than only subscription-level assignments.
- --include-inherited requests inherited assignments.
- roleDefinitionName displays the assigned role name.
- scope displays the resource hierarchy where the role applies.
- principalType identifies the type of assigned principal.

Two existing role assignments were identified.

### 12.2. Storage Blob Data Contributor

The first role was:

```text
Storage Blob Data Contributor
```

Its scope was the Terraform state container:

```text
Resource Group: rg-terraform-state
Storage Account: sttfstatezivkovic26
Blob Container: tfstate
```

The resource hierarchy was:

```text
Azure Subscription
    |
    v
rg-terraform-state
    |
    v
sttfstatezivkovic26
    |
    v
blobServices/default
    |
    v
containers/tfstate
```

The Storage Blob Data Contributor role provides permissions
for working with Azure Blob Storage data.

In the existing Terraform automation, this role supported
access to the remote Terraform state container.

Terraform state can contain important infrastructure metadata
and potentially sensitive values.

Docker registry publishing does not require access to this
Terraform state container.

### 12.3. Contributor

The second role was:

```text
Contributor
```

Its scope was:

```text
rg-github-oidc-lab
```

The Contributor role provides broad resource management
permissions within its assigned scope.

It does not normally permit assigning Azure RBAC roles
to other identities.

The existing Contributor assignment supported the Azure
infrastructure automation developed in earlier lessons.

Docker image publishing does not require general Contributor
permissions over this resource group.

### 12.4. Identity Separation Decision

Reusing the existing Terraform identity would have combined
multiple automation responsibilities into one security principal.

That identity already had permissions associated with:

- Terraform remote state.
- Azure resource management.

The Docker delivery pipeline required only container registry
publishing permissions.

The selected architecture therefore introduced a separate
Docker application identity.

```text
Terraform identity
    |
    +-- Storage Blob Data Contributor
    |       |
    |       +-- Terraform state container
    |
    +-- Contributor
            |
            +-- Terraform OIDC lab resource group


Docker identity
    |
    +-- AcrPush
            |
            +-- Dedicated Azure Container Registry
```

This approach reduces unnecessary permission sharing.

It also simplifies auditing and cleanup.

The inspected role assignments established the relevant
direct and inherited permissions visible through the
performed subscription-level inspection.

The inspection was not an exhaustive audit of every possible
permission across all tenants, subscriptions and group
memberships.

## 13. Existing Federated Credential Inspection

### 13.1. Federated Identity Credentials

A Federated Credential defines a trust relationship between
a Microsoft Entra application and an external identity provider.

Instead of authenticating using a stored client secret,
the external workload presents an identity token issued
by the trusted identity provider.

Microsoft Entra ID validates the token against the
configured trust relationship.

For GitHub Actions, the identity provider is GitHub.

### 13.2. Existing Credential Inventory

The existing Terraform Federated Credentials were inspected.

```bash
az ad app federated-credential list \
  --id "$EXISTING_CLIENT_ID" \
  --query "[].{Name:name,Issuer:issuer,Subject:subject,Audiences:audiences}" \
  --output json
```

Command explanation:

- az ad app federated-credential list retrieves the
  Federated Credentials configured on an application.
- --id identifies the application.
- name identifies each credential configuration.
- issuer identifies the external identity provider.
- subject identifies the trusted external workload context.
- audiences identifies the accepted token audiences.

Two Federated Credentials were identified:

```text
github-dev-oidc
github-main-oidc
```

### 13.3. Environment-Based Federated Credential

The first credential used the following subject:

```text
repo:Tomislav89@15340421/azure-learning-labs@1325714503:environment:dev
```

This subject identifies the GitHub repository and the
dev GitHub environment context.

A workflow job using the dev environment can receive
an environment-based OIDC subject.

The subject does not independently establish that the job
originated from the main branch.

GitHub environment protection rules and deployment branch
restrictions can provide additional controls.

### 13.4. Branch-Based Federated Credential

The second credential used the following subject:

```text
repo:Tomislav89@15340421/azure-learning-labs@1325714503:ref:refs/heads/main
```

This subject identifies the repository and main branch
reference context.

The repository owner and repository identifiers embedded
in the subject provide identity information beyond the
human-readable names.

The exact subject format was retrieved from the existing
working configuration.

It was not replaced with a simplified example subject.

This was important because Microsoft Entra ID evaluates
the configured subject against the subject in the incoming
OIDC token.

### 13.5. Issuer

Both credentials used:

```text
https://token.actions.githubusercontent.com
```

The issuer identifies GitHub Actions as the external
identity provider.

Microsoft Entra ID validates the incoming token and
its issuer against the configured trust relationship.

### 13.6. Audience

Both credentials used:

```text
api://AzureADTokenExchange
```

The audience identifies the intended recipient or token
exchange context.

The issuer, subject and audience must satisfy the
Federated Credential configuration.

A token intended for a different audience should not be
accepted by this configured trust relationship.

### 13.7. Branch Context Versus Environment Context

The Docker pipeline was designed to use the main branch
subject rather than the dev environment subject.

The Docker delivery job therefore did not declare:

```yaml
environment: dev
```

Adding that environment declaration could change the OIDC
subject associated with the job.

The configured branch-based Federated Credential would
then no longer necessarily match the resulting token.

The selected configuration kept the Docker authentication
context separate from the existing Terraform environment
configuration.

## 14. Azure Container Registry Provisioning

### 14.1. Dedicated Resource Group

A dedicated Azure Resource Group was created.

```bash
az group create \
  --name rg-docker-cicd-lab \
  --location northeurope \
  --output table
```

Command explanation:

- az group create creates or updates an Azure Resource Group.
- --name specifies the resource group name.
- --location specifies the resource group metadata location.
- northeurope identifies the Azure North Europe region.
- --output table displays the result in tabular format.

The dedicated resource group provided a clear lifecycle
boundary for the temporary Docker registry infrastructure.

The Microsoft Entra application objects were not contained
inside this resource group.

Deleting the resource group would therefore not independently
remove the App Registration or Service Principal.

Those identity objects required separate cleanup operations.

### 14.2. Registry Name Availability

Azure Container Registry names must be globally unique.

The selected name was checked before provisioning.

```bash
az acr check-name \
  --name acrdockercicdlab2026 \
  --output json
```

Command explanation:

- az acr check-name checks whether the registry name
  satisfies the naming and availability requirements.
- --name specifies the proposed registry name.
- --output json returns the structured validation result.

The selected name was available.

### 14.3. Registry SKU Selection

Azure Container Registry supports different service tiers.

The Basic SKU was selected for this temporary learning lab.

The requirements were:

- Store a small production Docker image.
- Authenticate using Microsoft Entra ID.
- Publish images using Docker CLI.
- Inspect image tags and digests.
- Validate an automated CI/CD workflow.

The lab did not require advanced registry capabilities
associated with larger production environments.

The Basic SKU reduced the cost of the temporary
registry infrastructure.

The registry was a billable Azure resource.

The exact final invoiced amount was not independently
verified during this lesson.

### 14.4. Registry Creation

The registry was created using:

```bash
az acr create \
  --resource-group rg-docker-cicd-lab \
  --name acrdockercicdlab2026 \
  --location northeurope \
  --sku Basic \
  --admin-enabled false \
  --public-network-enabled true \
  --role-assignment-mode rbac \
  --output table
```

Command explanation:

- az acr create provisions an Azure Container Registry.
- --resource-group selects the resource group.
- --name specifies the globally unique registry name.
- --location selects the Azure region.
- --sku Basic selects the Basic service tier.
- --admin-enabled false disables the registry admin account.
- --public-network-enabled true enables public network access.
- --role-assignment-mode rbac selects the traditional
  registry-level RBAC permission mode.
- --output table displays the provisioning result.

The registry was successfully provisioned on December 8, 2026.

The recorded creation time was:

```text
2026-12-08T21:29:52Z
```

### 14.5. Registry Admin Account

The registry admin account was disabled.

The admin account provides registry-level credentials
that are separate from the Microsoft Entra identity
authentication model used in this lesson.

The Docker pipeline did not require these credentials.

Instead, authentication was performed using:

- GitHub Actions OIDC.
- Microsoft Entra ID.
- Azure RBAC.
- Azure CLI registry authentication.

Disabling the admin account avoided introducing an
unnecessary alternative credential mechanism.

### 14.6. Public Network Access

Public network access was enabled.

The pipeline used GitHub-hosted runners that needed
network connectivity to the Azure Container Registry
public endpoint.

Public network access does not mean that anonymous
image publishing is permitted.

Network accessibility and authentication are separate
security controls.

The registry required authenticated access.

A production environment could use additional network
restrictions, private endpoints and appropriately
connected runners.

Private registry networking was outside the scope
of this lab.

### 14.7. Registry Permission Mode

The registry was created using:

```bash
--role-assignment-mode rbac
```

This selected the traditional registry-level permission mode.

The resulting registry configuration reported:

```text
LegacyRegistryPermissions
```

The selected mode supported the AcrPush role assignment
used in this lesson.

Azure Container Registry also supports repository-level
permission models using attribute-based access control.

The role selection must correspond to the registry's
configured permission mode.

The lab did not implement repository-level ABAC restrictions.

### 14.8. Registry Configuration Validation

The registry configuration was inspected after provisioning.

```bash
az acr show \
  --name acrdockercicdlab2026 \
  --resource-group rg-docker-cicd-lab \
  --query "{Name:name,LoginServer:loginServer,SKU:sku.name,ProvisioningState:provisioningState,AdminEnabled:adminUserEnabled,AnonymousPullEnabled:anonymousPullEnabled,PublicNetworkAccess:publicNetworkAccess,RoleAssignmentMode:roleAssignmentMode}" \
  --output json
```

The observed configuration included:

| Property | Value |
|---|---|
| Registry name | acrdockercicdlab2026 |
| Login server | acrdockercicdlab2026.azurecr.io |
| SKU | Basic |
| Provisioning state | Succeeded |
| Admin account | Disabled |
| Anonymous pull | Disabled |
| Public network access | Enabled |
| Role assignment mode | LegacyRegistryPermissions |

The registry was ready for identity and authorization
configuration.

### 14.9. Registry Name and Login Server

The registry resource name was:

```text
acrdockercicdlab2026
```

The registry login server was:

```text
acrdockercicdlab2026.azurecr.io
```

The Azure CLI registry login command uses the registry name:

```bash
az acr login --name acrdockercicdlab2026
```

Docker image references use the registry login server:

```text
acrdockercicdlab2026.azurecr.io/devops-go:example-tag
```

The image reference consists of:

```text
Registry login server / Repository name : Image tag
```

The registry name and login server are related but are
used in different command contexts.

## 15. Dedicated Docker App Registration

### 15.1. Existing Application Name Check

Before creating the Docker App Registration, the selected
application display name was checked.

```bash
az ad app list \
  --display-name github-actions-docker-oidc \
  --output json
```

Observed result:

```json
[]
```

No matching application was returned.

This reduced the risk of accidentally creating another
application with the same display name.

Application display names are not guaranteed to be unique.

Object IDs and Application Client IDs are the appropriate
identifiers for precise application management.

### 15.2. Application Creation

The dedicated Docker App Registration was created.

```bash
az ad app create \
  --display-name github-actions-docker-oidc \
  --sign-in-audience AzureADMyOrg \
  --query "{Name:displayName,ClientId:appId,ObjectId:id,Audience:signInAudience}" \
  --output json
```

Command explanation:

- az ad app create creates a Microsoft Entra application.
- --display-name assigns a human-readable application name.
- --sign-in-audience AzureADMyOrg creates a single-tenant
  application configuration.
- --query selects the relevant identity properties.

The application was created successfully.

Its Application Client ID was:

```text
9a30c199-e615-46e7-80d4-680b8223faaf
```

Its App Registration Object ID was:

```text
262c7818-e748-4b4a-bb8c-e8f5bb3755b4
```

These identifiers describe the historical lab application.

The application was removed during the final cleanup.

Recreating the application will generate new identifiers.

### 15.3. Client ID Variable

The Docker Application Client ID was stored in a Bash variable.

```bash
DOCKER_CLIENT_ID="9a30c199-e615-46e7-80d4-680b8223faaf"
```

This variable was used throughout the identity configuration
and cleanup operations.

The value is not a password or authentication secret.

No application client secret was created for the Docker
OIDC identity during this lesson.

### 15.4. Service Principal Creation

The corresponding Service Principal was created.

```bash
az ad sp create \
  --id "$DOCKER_CLIENT_ID" \
  --query "{Name:displayName,ClientId:appId,ObjectId:id,Enabled:accountEnabled,Type:servicePrincipalType}" \
  --output json
```

Command explanation:

- az ad sp create creates a Service Principal for the
  specified application.
- --id identifies the existing App Registration.
- The query returns the principal name, identifiers,
  enabled state and principal type.

The resulting Service Principal was enabled.

Its type was Application.

Its Object ID was:

```text
e6a1cfd5-46ed-499a-970e-07de525699fc
```

This Object ID was different from the App Registration
Object ID.

The Service Principal was subsequently used as the
assignee of the Azure RBAC role.

### 15.5. Service Principal Object ID Retrieval

The Service Principal Object ID was retrieved dynamically.

```bash
DOCKER_SP_OBJECT_ID=$(az ad sp show \
  --id "$DOCKER_CLIENT_ID" \
  --query id \
  --output tsv)
```

The registry resource ID was also retrieved dynamically.

```bash
ACR_ID=$(az acr show \
  --name acrdockercicdlab2026 \
  --resource-group rg-docker-cicd-lab \
  --query id \
  --output tsv)
```

The variables were inspected.

```bash
echo "$DOCKER_CLIENT_ID"

echo "$DOCKER_SP_OBJECT_ID"

echo "$ACR_ID"
```

The first variable identified the application.

The second variable identified the security principal.

The third variable identified the Azure resource that
would receive the role assignment.

### 15.6. Azure Resource ID Structure

The Azure Container Registry resource ID followed this
structure:

```text
/subscriptions/<subscription-id>
/resourceGroups/rg-docker-cicd-lab
/providers/Microsoft.ContainerRegistry
/registries/acrdockercicdlab2026
```

The actual Azure resource ID is a single continuous string.

It contains:

- Subscription identifier.
- Resource group name.
- Resource provider namespace.
- Resource type.
- Resource name.

The full resource ID was used as the Azure RBAC scope.

This avoided granting permissions over the entire
subscription or resource group.

## 16. Docker Azure RBAC Configuration

### 16.1. Authentication Versus Authorization

Authentication establishes the identity of a workload.

Authorization determines which operations that identity
is permitted to perform.

Successful Microsoft Entra authentication does not
automatically provide access to every Azure resource.

The authenticated identity must possess the required
Azure permissions.

For the Docker pipeline, the required permission was
container image publishing.

### 16.2. AcrPull Versus AcrPush

The traditional Azure Container Registry permission model
includes roles such as AcrPull and AcrPush.

| Role | Pull images | Push images |
|---|---|---|
| AcrPull | Yes | No |
| AcrPush | Yes | Yes |

AcrPull is suitable for workloads that only retrieve
container images.

AcrPush is suitable for workloads that publish and
retrieve container images.

The Docker delivery pipeline needed to publish images.

AcrPush was therefore selected.

The role did not provide general Contributor permissions
over the resource group or subscription.

### 16.3. Role Assignment Creation

The AcrPush role was assigned to the Docker Service Principal.

```bash
az role assignment create \
  --assignee-object-id "$DOCKER_SP_OBJECT_ID" \
  --assignee-principal-type ServicePrincipal \
  --role AcrPush \
  --scope "$ACR_ID" \
  --output json
```

Command explanation:

- az role assignment create creates an Azure RBAC assignment.
- --assignee-object-id identifies the security principal.
- --assignee-principal-type ServicePrincipal explicitly
  identifies the principal type.
- --role AcrPush selects the registry publishing role.
- --scope "$ACR_ID" restricts the assignment to the
  dedicated registry resource.
- --output json displays the resulting assignment.

Using the Service Principal Object ID directly also avoids
an unnecessary name-based identity lookup.

The assignment was created on December 9, 2026.

Its recorded creation time was approximately:

```text
2026-12-09T19:45:17Z
```

The role assignment identifier was:

```text
5943eb64-42dd-4eff-a341-5eda56602f43
```

This identifier was later used to remove the exact
role assignment during cleanup.

### 16.4. Role Definition Versus Role Assignment

A role definition describes a set of permissions.

A role assignment connects that role definition to:

- A security principal.
- An Azure resource scope.

The AcrPush role definition existed independently
of this lab.

The role assignment was created specifically for
the Docker Service Principal.

Deleting the role assignment removes that principal's
grant at the selected scope.

It does not delete the built-in AcrPush role definition.

### 16.5. Role Assignment Validation

The Docker Service Principal permissions were inspected.

```bash
az role assignment list \
  --assignee "$DOCKER_SP_OBJECT_ID" \
  --all \
  --include-inherited \
  --query "[].{Role:roleDefinitionName,Scope:scope,PrincipalType:principalType}" \
  --output table
```

The inspection returned one relevant role assignment:

```text
Role: AcrPush
Principal type: ServicePrincipal
Scope: Dedicated Azure Container Registry
```

The Docker Service Principal did not receive the existing
Terraform Storage Blob Data Contributor or Contributor
assignments.

### 16.6. Scope Hierarchy

Azure RBAC supports different resource hierarchy scopes.

Examples include:

```text
Management Group
    |
    v
Subscription
    |
    v
Resource Group
    |
    v
Individual Resource
```

A role assignment at a broader scope can apply to
resources beneath that scope.

The selected assignment was created directly at the
individual Azure Container Registry resource.

This restricted the Docker identity's relevant Azure
permissions to the intended registry.

### 16.7. Least Privilege Limitations

The selected AcrPush role was appropriate for the lab.

However, it was assigned at the entire registry scope.

It was not restricted to the devops-go repository alone.

A larger shared registry could require repository-level
permission isolation.

The lab used a dedicated registry containing only the
Docker CI/CD workload.

## 17. OpenID Connect Authentication

### 17.1. Traditional Client Secret Authentication

A traditional application authentication configuration
may require:

- Application Client ID.
- Tenant ID.
- Client secret.

The client secret must be protected and stored securely.

Long-lived secrets introduce operational responsibilities:

- Secret storage.
- Secret rotation.
- Expiration management.
- Exposure prevention.
- Revocation after compromise.

A CI/CD system using a client secret must be able to
retrieve that secret during authentication.

The Docker pipeline avoided this authentication model.

### 17.2. Workload Identity Federation

Workload Identity Federation allows an external workload
to authenticate using a trusted identity token.

GitHub Actions can request an OIDC token representing
the workflow execution context.

Microsoft Entra ID can exchange that token for an
Azure access token when the configured trust conditions
are satisfied.

The pipeline does not need to store a long-lived Azure
application client secret.

The resulting access token is still a sensitive
authentication credential and must be protected.

### 17.3. JWT Identity Token

An OIDC identity token is commonly represented as
a JSON Web Token (JWT).

A JWT consists of three encoded components:

```text
Header.Payload.Signature
```

The header describes token metadata.

The payload contains claims describing the identity
and authentication context.

The signature allows the receiving service to validate
the token's authenticity.

Encoding is not encryption.

A token must not be printed into public logs simply
because its contents are encoded.

The complete OIDC token was not manually exposed
during this lesson.

### 17.4. Relevant OIDC Claims

The relevant claims included:

| Claim | Meaning |
|---|---|
| iss | Token issuer |
| sub | Token subject |
| aud | Intended audience |
| exp | Token expiration time |
| iat | Token issuance time |

GitHub tokens can also contain additional workflow
and repository context claims.

The configured Federated Credential primarily matched
the issuer, subject and audience.

Additional claims visible in authentication logs do not
automatically become enforced trust conditions.

### 17.5. OIDC Authentication Sequence

```mermaid
sequenceDiagram
    participant G as GitHub Actions Runner
    participant O as GitHub OIDC Provider
    participant E as Microsoft Entra ID
    participant A as Azure Container Registry

    G->>O: Request OIDC identity token
    O-->>G: Signed identity token
    G->>E: Request token exchange
    E->>E: Validate token and federated trust
    E-->>G: Azure access token
    G->>A: Registry authentication
    A-->>G: Registry authentication result
    G->>A: Publish validated Docker image
    A-->>G: Image push result and digest
```

The authentication sequence separates several operations.

First, GitHub issues the external identity token.

Second, Microsoft Entra ID validates the token and
the application trust relationship.

Third, Azure authentication establishes the workload's
access context.

Fourth, Azure Container Registry authentication prepares
Docker to communicate with the registry.

Finally, registry authorization determines whether
the requested image operation is permitted.

### 17.6. OIDC Token Permission

The GitHub Actions delivery job requires:

```yaml
permissions:
  contents: read
  id-token: write
```

The id-token permission allows the workflow job to
request an OIDC token.

The word write in this permission does not mean that
the job can write arbitrary Azure resources.

Azure permissions are determined separately by
Microsoft Entra authentication and Azure RBAC.

## 18. Docker Federated Credential Configuration

### 18.1. Existing Main Branch Credential Retrieval

The existing Terraform main branch Federated Credential
was used as a reference for the exact trusted GitHub
subject format.

```bash
az ad app federated-credential list \
  --id "$EXISTING_CLIENT_ID" \
  --query "[?name=='github-main-oidc']" \
  --output json
```

Command explanation:

- The JMESPath filter selects the credential whose
  name matches github-main-oidc.
- The returned configuration contains the existing
  issuer, subject and audience.

The Docker identity would trust the same repository
and main branch context.

The identity itself and its Azure RBAC permissions
would remain separate.

### 18.2. Federated Credential JSON File

A temporary JSON configuration file was created.

```bash
cat <<'EOF' > /tmp/docker-federated-credential.json
{
  "name": "github-docker-main-oidc",
  "issuer": "https://token.actions.githubusercontent.com",
  "subject": "repo:Tomislav89@15340421/azure-learning-labs@1325714503:ref:refs/heads/main",
  "description": "GitHub Actions OIDC authentication for Docker CI/CD",
  "audiences": [
    "api://AzureADTokenExchange"
  ]
}
EOF
```

Command explanation:

- cat receives the heredoc content.
- <<'EOF' begins a quoted heredoc.
- Quoting the delimiter prevents shell variable expansion
  within the supplied content.
- > writes the content into the specified file.
- /tmp is used for temporary local files.
- EOF terminates the heredoc.

The JSON file describes the external identity trust
configuration.

It does not contain a client secret or access token.

The file is not required inside the Git repository.

### 18.3. JSON Property Explanation

The name property identifies the Federated Credential.

The issuer property identifies GitHub's OIDC provider.

The subject property identifies the trusted repository
and main branch context.

The description property documents the credential's
intended purpose.

The audiences array identifies the accepted audience
for the token exchange.

### 18.4. JSON Syntax Validation

The JSON file was validated before being submitted
to Microsoft Entra ID.

```bash
python3 -m json.tool /tmp/docker-federated-credential.json
```

Command explanation:

- python3 invokes the Python interpreter.
- -m executes a Python module.
- json.tool is a standard library JSON validation
  and formatting utility.
- The final argument identifies the JSON file.

A valid JSON document is parsed and displayed in
formatted form.

Invalid JSON produces a parsing error.

This validates JSON syntax.

It does not validate whether Microsoft Entra ID will
accept every property or whether the configured subject
will match an actual GitHub token.

Those properties require subsequent identity configuration
and authentication testing.

### 18.5. Federated Credential Creation

The Federated Credential was created using:

```bash
az ad app federated-credential create \
  --id "$DOCKER_CLIENT_ID" \
  --parameters /tmp/docker-federated-credential.json \
  --output json
```

Command explanation:

- az ad app federated-credential create creates a
  Federated Credential on an App Registration.
- --id selects the Docker application.
- --parameters supplies the JSON configuration file.
- --output json displays the resulting credential object.

The credential was created successfully.

Its Object ID was:

```text
81f6cce3-8cbd-4375-a6ba-e76c4a7a77f0
```

The credential was later removed using this identifier.

### 18.6. Federated Credential Validation

The application credential configuration was inspected.

```bash
az ad app federated-credential list \
  --id "$DOCKER_CLIENT_ID" \
  --query "[].{Name:name,Issuer:issuer,Subject:subject,Audiences:audiences}" \
  --output json
```

The inspection confirmed one configured Federated Credential.

Its properties matched the intended:

- Credential name.
- GitHub issuer.
- Main branch subject.
- Azure token exchange audience.

The presence of the credential established that the
trust configuration had been created.

A successful GitHub Actions authentication test was
still required.

### 18.7. Federated Trust Security Boundary

The Docker and Terraform applications were separate
Microsoft Entra identities.

Their Azure RBAC assignments were also separate.

However, the Docker Federated Credential trusted the
same repository and main branch context used by one
of the Terraform Federated Credentials.

The Docker credential did not restrict authentication
to one specific workflow filename.

Another eligible workflow executing within the trusted
repository and main branch context could potentially
request an OIDC token matching the same subject.

Therefore, the separate application identities reduced
permission sharing but did not establish complete
workflow-specific trust isolation.

Production environments may require additional controls,
including:

- Protected GitHub environments.
- Restricted deployment branches.
- Required reviewers.
- Workflow file ownership rules.
- Protected main branches.
- More restrictive supported OIDC trust configurations.

## 19. GitHub Repository Variable Configuration

### 19.1. Required Authentication Identifiers

The Azure login action required:

- Application Client ID.
- Microsoft Entra Tenant ID.
- Azure Subscription ID.

These values identify the authentication and Azure
subscription context.

They do not replace the OIDC identity token.

### 19.2. Application Client ID Retrieval

The Docker Application Client ID was retrieved again
during the GitHub configuration phase.

```bash
DOCKER_CLIENT_ID=$(az ad app show \
  --id "9a30c199-e615-46e7-80d4-680b8223faaf" \
  --query appId \
  --output tsv)
```

The application was still present at this stage.

The returned value was assigned to the Bash variable.

### 19.3. Tenant ID Retrieval

The Microsoft Entra Tenant ID was retrieved from
the active Azure account.

```bash
AZURE_TENANT_ID=$(az account show \
  --query tenantId \
  --output tsv)
```

The tenant ID identifies the Microsoft Entra directory
used during authentication.

### 19.4. Subscription ID Retrieval

The active Azure Subscription ID was retrieved.

```bash
AZURE_SUBSCRIPTION_ID=$(az account show \
  --query id \
  --output tsv)
```

The subscription ID identifies the Azure subscription
containing the target registry.

### 19.5. Identifier Validation

The values were inspected before configuring GitHub.

```bash
echo "$DOCKER_CLIENT_ID"

echo "$AZURE_TENANT_ID"

echo "$AZURE_SUBSCRIPTION_ID"
```

These commands display the identifier values.

They do not authenticate the workload.

No client secret or access token was displayed.

### 19.6. GitHub Variables Versus Secrets

GitHub Actions variables are intended for non-secret
configuration values.

GitHub Actions secrets are intended for sensitive
values requiring protected storage.

The identifiers used by this OIDC configuration are
not authentication secrets by themselves.

The Docker pipeline therefore used repository variables.

No Azure client secret was stored in GitHub.

The Azure login action obtained the necessary workload
identity token during workflow execution.

### 19.7. Existing GitHub Configuration

Before adding Docker variables, the existing Terraform
configuration was inspected.

Existing repository variables:

```text
AZURE_DEPLOY_CLIENT_ID
AZURE_PR_CLIENT_ID
AZURE_SUBSCRIPTION_ID
AZURE_TENANT_ID
```

Existing dev environment variables:

```text
AZURE_DEPLOY_CLIENT_ID
AZURE_SUBSCRIPTION_ID
AZURE_TENANT_ID
```

These variables belonged to previous Terraform automation.

They were preserved.

### 19.8. Dedicated Docker Repository Variables

The following repository variables were created:

| GitHub variable | Assigned value |
|---|---|
| ACR_AZURE_CLIENT_ID | Docker Application Client ID |
| ACR_AZURE_TENANT_ID | Microsoft Entra Tenant ID |
| ACR_AZURE_SUBSCRIPTION_ID | Azure Subscription ID |

The variables were created through the GitHub web interface.

Navigation:

```text
Repository
    |
    v
Settings
    |
    v
Secrets and variables
    |
    v
Actions
    |
    v
Variables
    |
    v
New repository variable
```

The ACR prefix distinguished Docker authentication
configuration from Terraform authentication configuration.

This naming separation simplified the final cleanup.

### 19.9. Variable References in GitHub Actions

Repository variables are referenced using the vars context.

```yaml
client-id: ${{ vars.ACR_AZURE_CLIENT_ID }}
tenant-id: ${{ vars.ACR_AZURE_TENANT_ID }}
subscription-id: ${{ vars.ACR_AZURE_SUBSCRIPTION_ID }}
```

The expressions are evaluated by GitHub Actions.

They are not Bash variable references.

For comparison, a Bash variable is referenced using:

```bash
echo "$DOCKER_CLIENT_ID"
```

A GitHub Actions expression uses the following syntax:

```text
${{ context.property }}
```

A Bash variable uses the following syntax:

```text
$VARIABLE_NAME
```

These mechanisms operate in different evaluation contexts.

## 20. Dedicated Docker OIDC Authentication Test

### 20.1. Purpose

Before implementing the complete Docker delivery job,
a dedicated authentication workflow was created.

The purpose was to isolate and validate:

- GitHub OIDC token permission.
- Microsoft Entra Federated Credential matching.
- Azure login action configuration.
- Azure subscription selection.
- Service Principal authentication.
- Azure Container Registry login.

This separated identity troubleshooting from application
building, vulnerability scanning and artifact transfer.

### 20.2. Workflow File

The dedicated workflow file was:

```text
.github/workflows/docker-oidc-test.yml
```

Its workflow name was:

```text
Docker ACR OIDC Login Test
```

The workflow used manual execution.

It did not build or publish a Docker image.

### 20.3. Initial Azure Login Action Version

The initial workflow used:

```yaml
uses: azure/login@v2
```

The workflow authenticated successfully.

However, the execution logs contained a Node.js 20
deprecation warning.

The authentication functionality itself was successful.

The action version was subsequently updated.

### 20.4. Initial Workflow Commit

The initial authentication workflow was committed as:

```text
6b7d08b
```

This commit introduced the dedicated Docker OIDC
authentication validation workflow.

### 20.5. Azure Login Action Update

The Azure login action reference was updated using:

```bash
sed -i 's|azure/login@v2|azure/login@v3.1.0|' \
  .github/workflows/docker-oidc-test.yml
```

Command explanation:

- sed performs text processing.
- -i modifies the target file in place.
- s performs a substitution.
- The pipe character is used as the substitution delimiter.
- azure/login@v2 is the original action reference.
- azure/login@v3.1.0 is the replacement action reference.

Using a pipe delimiter avoids escaping the slash
inside the action name.

The updated action reference was inspected and committed.

The corresponding commit was:

```text
d322ce4
```

The workflow was executed again successfully.

The final Docker CI/CD delivery job also used
azure/login@v3.1.0.

### 20.6. Final Authentication Workflow

The final authentication test workflow was:

```yaml
name: Docker ACR OIDC Login Test

on:
  workflow_dispatch:

permissions:
  contents: read
  id-token: write

jobs:
  acr-login-test:
    runs-on: ubuntu-latest

    steps:
      - name: Login to Azure using OIDC
        uses: azure/login@v3.1.0
        with:
          client-id: ${{ vars.ACR_AZURE_CLIENT_ID }}
          tenant-id: ${{ vars.ACR_AZURE_TENANT_ID }}
          subscription-id: ${{ vars.ACR_AZURE_SUBSCRIPTION_ID }}

      - name: Verify Azure identity
        run: |
          az account show \
            --query "{Subscription:name,Identity:user.name,IdentityType:user.type}" \
            --output json

      - name: Login to Azure Container Registry
        run: |
          az acr login --name acrdockercicdlab2026
```

This configuration is retained for documentation
and historical reference.

The Azure resources and GitHub variables required by
this workflow were removed during cleanup.

The workflow must not be expected to authenticate
successfully without recreating those prerequisites.

### 20.7. Azure Login Step

The authentication step invokes:

```yaml
uses: azure/login@v3.1.0
```

The action receives the three repository variables.

The action requests a GitHub OIDC token and performs
the Azure authentication process.

The GitHub job must have id-token: write permission.

The Microsoft Entra application must contain a matching
Federated Credential.

The Service Principal must possess the Azure permissions
required by subsequent operations.

### 20.8. Azure Identity Verification

The following command verifies the active Azure context:

```bash
az account show \
  --query "{Subscription:name,Identity:user.name,IdentityType:user.type}" \
  --output json
```

The selected properties identify:

- The active subscription.
- The authenticated identity.
- The identity type.

The observed subscription was:

```text
Azure subscription 1
```

The observed identity type was:

```text
servicePrincipal
```

The identity value was masked in the GitHub Actions log.

The masked value was not used as independent evidence
of the exact application identifier.

### 20.9. Observed OIDC Token Context

The successful authentication logs displayed the
following issuer:

```text
https://token.actions.githubusercontent.com
```

The observed subject was:

```text
repo:Tomislav89@15340421/azure-learning-labs@1325714503:ref:refs/heads/main
```

The observed audience was:

```text
api://AzureADTokenExchange
```

The workflow reference was:

```text
Tomislav89/azure-learning-labs/.github/workflows/docker-oidc-test.yml@refs/heads/main
```

The issuer, subject and audience matched the configured
Federated Credential.

The workflow reference provided additional diagnostic
context.

It was not an independently configured restriction
in the Federated Credential used by this lab.

### 20.10. Azure Container Registry Login

The registry authentication command was:

```bash
az acr login --name acrdockercicdlab2026
```

Command explanation:

- az acr login authenticates the local Docker client
  context to the selected Azure Container Registry.
- --name identifies the registry resource.
- The command uses the existing authenticated Azure
  CLI context.

Observed result:

```text
Login Succeeded
```

The registry login operation completed successfully.

This established that the GitHub-hosted runner could
authenticate to the registry.

It did not independently prove that a Docker image
could be published successfully.

The actual AcrPush operation was validated later
during the complete delivery pipeline execution.

### 20.11. Authentication Cleanup

The Azure login action performed post-job cleanup.

The observed cleanup included:

```bash
az account clear
```

This clears the Azure CLI subscription and account
context from its local configuration.

The GitHub-hosted runner was also an ephemeral
execution environment.

The workflow did not store a long-lived Azure
client secret.

### 20.12. Local Workstation Authentication Boundary

The dedicated Docker OIDC test authenticated inside
the GitHub-hosted runner.

The later Docker delivery job also authenticated
inside a GitHub-hosted runner.

The developer workstation was not used to perform
the Docker registry login operation for this lesson.

Consequently, the Docker CI/CD cleanup did not require
removing a newly created local ACR Docker login
session from the developer workstation.

This differs from the previous manual Azure Container
Registry lesson, where registry authentication was
performed locally.

## 21. Azure Infrastructure and Identity Summary

The Azure infrastructure and identity configuration
established the following capabilities:

- A dedicated Basic Azure Container Registry.
- A dedicated Docker App Registration.
- A corresponding Docker Service Principal.
- Registry-scoped AcrPush authorization.
- GitHub Actions OIDC authentication.
- Main branch Federated Credential matching.
- Dedicated GitHub repository variables.
- Successful Azure subscription authentication.
- Successful Azure Container Registry login.

The existing Terraform identity was preserved.

The existing Terraform remote state permissions were
not assigned to the Docker identity.

The existing Terraform resource management permissions
were not assigned to the Docker identity.

The infrastructure was ready for integration with
the complete Docker CI/CD pipeline.

The next implementation stage introduced automated
application testing, production image building,
image inspection and container runtime validation.


## 22. Docker Continuous Integration Pipeline

### 22.1. Implementation Objectives

After successfully provisioning Azure Container Registry
and validating GitHub Actions OIDC authentication, the
next stage introduced the Continuous Integration pipeline.

The CI pipeline was designed to validate the application
before allowing its production image to be published.

The implementation consisted of:

- Application source code preparation.
- Automated Go unit testing.
- Production Docker image building.
- Docker image metadata inspection.
- Container runtime smoke testing.
- Runtime security configuration.
- Automated failure handling.
- Temporary container cleanup.

Container vulnerability scanning and artifact versioning
were introduced in subsequent implementation stages.

### 22.2. Application Directory

The application was located in:

```text
docker/multistage-lab/
```

The application was originally introduced during the
Docker multi-stage build lesson.

It was subsequently used to demonstrate:

- Docker image optimization.
- Non-root container execution.
- Operating system package remediation.
- Container health checks.
- Runtime security restrictions.
- Docker Compose production configuration.
- Azure Container Registry publishing.

The same application was reused for CI/CD automation.

This allowed the lesson to focus on delivery automation
rather than introducing an unrelated application.

### 22.3. Application Technology

The application was implemented using Go.

It provided a small HTTP server listening on port 8080.

The application returned the following response:

```text
Hello from Docker Multi-stage Build Lab!
```

The application used the Go standard library.

Its simplicity made it suitable for demonstrating:

- Automated unit testing.
- Compiled application binaries.
- Multi-stage Docker builds.
- Container health checks.
- HTTP smoke testing.
- Vulnerability scanning of compiled binaries.

### 22.4. CI Validation Layers

The implemented CI pipeline used several validation layers.

| Validation layer | Purpose |
|---|---|
| Unit testing | Validate application logic |
| Docker build | Validate production image construction |
| Image inspection | Inspect image configuration |
| Health check | Validate container health |
| HTTP smoke test | Validate application runtime response |
| Vulnerability scanning | Enforce the configured security policy |

These validation layers serve different purposes.

A successful unit test does not guarantee that the
production container can start.

A successful Docker build does not guarantee that
the application responds correctly.

A healthy container does not guarantee that its
application response matches the expected content.

A successful runtime test does not guarantee that
the image satisfies a vulnerability scanning policy.

Combining multiple validation layers provides more
meaningful confidence than relying on a single test.

## 23. Go Development Environment Validation

### 23.1. Local Go Toolchain

The developer workstation did not have a native Go
toolchain available for the application testing exercise.

Installing Go directly into the workstation was not
necessary.

Docker was used to provide a temporary Go development
and testing environment.

This approach reused the existing Docker installation
and avoided introducing another host-level dependency.

### 23.2. Containerized Development Toolchain

A Docker image containing the Go compiler and development
tools was selected.

The initial image was:

```text
golang:1.27.4-alpine
```

This image contained the Go toolchain and an Alpine
Linux userspace.

It was used for local application unit testing.

The same Go version was initially used in the production
Dockerfile builder stage and the GitHub Actions unit
testing step.

The version was later updated to address vulnerabilities
identified during CI execution.

### 23.3. Existing Go Image Inspection

The local Docker image inventory was inspected.

```bash
docker image ls golang
```

Command explanation:

- docker image ls lists images known to the Docker engine.
- golang filters the listing by repository name.

No matching locally listed Go image was initially returned.

Docker build cache content and explicitly listed Docker
images are not necessarily the same thing.

A base image previously used by BuildKit may have cached
content without appearing as an ordinary tagged image
in this listing.

### 23.4. Go Toolchain Image Retrieval

The selected Go image was retrieved.

```bash
docker pull golang:1.27.4-alpine
```

Command explanation:

- docker pull retrieves an image from a container registry.
- golang identifies the image repository.
- 1.27.4-alpine identifies the selected image tag.

The observed local image identifier was:

```text
3f9f7b68d230
```

The reported disk usage was approximately 253 MB.

This image was used as a development toolchain.

It was not the final production application image.

The production Dockerfile copied only the compiled
application binary into a separate runtime stage.

### 23.5. Go Version Verification

The Go version was verified using:

```bash
docker run --rm golang:1.27.4-alpine go version
```

Command explanation:

- docker run creates and starts a container.
- --rm removes the container after its process exits.
- golang:1.27.4-alpine selects the container image.
- go version executes the Go version command inside
  the container.

Observed result:

```text
go version go1.27.4 linux/amd64
```

The command confirmed that the selected image provided
the required Go toolchain.

The temporary container was automatically removed.

The downloaded image remained available locally.

### 23.6. Benefits of Containerized Testing

Using a containerized development toolchain provides:

- Explicit toolchain version selection.
- Reduced host-level dependency installation.
- Consistent development and CI commands.
- Temporary execution environments.
- Easier toolchain version replacement.

However, a versioned Docker tag is not necessarily
immutable.

The image associated with a tag can change over time.

Digest-pinned images provide stronger control over
the exact image content used for testing.

Digest pinning was not implemented for the Go
toolchain image in this lesson.

## 24. Go Application Refactoring

### 24.1. Original Application Design

The original application registered an HTTP handler
using an anonymous function.

The handler logic was defined directly inside the
main function.

Although this implementation was suitable for the
initial Docker exercises, extracting the HTTP handler
into a named function made it easier to test.

### 24.2. Refactoring Objective

The refactoring objective was to separate:

- HTTP request handling.
- HTTP server initialization.

The HTTP handler would become independently callable
from an automated unit test.

The server initialization would remain inside main.

The expected HTTP response was intentionally preserved.

### 24.3. Application Source Code

The resulting application implementation was:

```go
package main

import (
    "fmt"
    "log"
    "net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello from Docker Multi-stage Build Lab!")
}

func main() {
    http.HandleFunc("/", helloHandler)

    log.Println("Server listening on port 8080")

    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

The application was stored in:

```text
docker/multistage-lab/main.go
```

The following command represents the file creation
approach used during the implementation:

```bash
cat <<'EOF' > docker/multistage-lab/main.go
package main

import (
    "fmt"
    "log"
    "net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello from Docker Multi-stage Build Lab!")
}

func main() {
    http.HandleFunc("/", helloHandler)

    log.Println("Server listening on port 8080")

    log.Fatal(http.ListenAndServe(":8080", nil))
}
EOF
```

This command is retained as historical documentation.

It is not necessary to execute it again against the
already completed repository.

The greater-than redirection operator overwrites the
target file.

### 24.4. Package Declaration

```go
package main
```

The main package identifies an executable Go application.

An executable application contains a main function
that serves as its entry point.

### 24.5. Standard Library Imports

```go
import (
    "fmt"
    "log"
    "net/http"
)
```

The fmt package provides formatted input and output
functionality.

The log package provides application logging
functionality.

The net/http package provides HTTP client and server
functionality.

The application does not require an external HTTP
framework.

### 24.6. Named HTTP Handler

```go
func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello from Docker Multi-stage Build Lab!")
}
```

The helloHandler function implements HTTP request
handling.

The w parameter represents the HTTP response writer.

The r parameter represents the incoming HTTP request.

The response writer is used to construct the HTTP
response returned to the client.

The fmt.Fprintln function writes the expected message
followed by a newline character.

The newline is relevant when comparing the exact
response body in a unit test.

The request parameter is part of the HTTP handler
function signature.

This simple handler does not inspect request-specific
properties.

### 24.7. HTTP Route Registration

```go
http.HandleFunc("/", helloHandler)
```

This registers the named handler with the default
HTTP request multiplexer.

Requests matching the registered pattern are handled
by helloHandler.

The handler can also be called directly from a unit
test without starting the complete HTTP server.

### 24.8. Application Logging

```go
log.Println("Server listening on port 8080")
```

This writes an application startup message.

The message later became visible in Docker container
logs during the smoke test cleanup.

The log message indicates that server startup is
being attempted.

By itself, the message does not prove that the server
successfully bound to the port.

The subsequent health check and HTTP request provide
runtime validation.

### 24.9. HTTP Server Initialization

```go
log.Fatal(http.ListenAndServe(":8080", nil))
```

The ListenAndServe function starts the HTTP server.

The address :8080 instructs the server to listen on
port 8080 on the available network interfaces.

The nil handler argument instructs the server to use
the default HTTP request multiplexer.

If ListenAndServe returns an error, log.Fatal logs
the error and terminates the application.

### 24.10. Go Module Configuration

The existing Go module was retained.

Its module identifier was:

```text
example.com/devops/multistage-lab
```

The go.mod file declared Go 1.23.

The Go toolchain used during this lesson was newer
than the version declared in go.mod.

The go directive and the exact installed compiler
version are related but distinct configuration values.

The go.mod file was not updated merely to match
the newer containerized compiler version.

## 25. Automated Go Unit Testing

### 25.1. Unit Testing Objective

A unit test validates a limited portion of application
behavior in isolation.

The application handler was selected as the unit
under test.

The test needed to verify:

- The HTTP response status code.
- The exact HTTP response body.

The unit test did not require:

- A running Docker application container.
- A published network port.
- An Azure resource.
- A container registry.
- A running external HTTP server.

### 25.2. Unit Test File

The unit test was stored in:

```text
docker/multistage-lab/main_test.go
```

Go recognizes files ending in _test.go as test files.

These files are included during Go test execution.

They are not ordinary application source files
included in a standard production executable build.

### 25.3. Unit Test Implementation

The test implementation was equivalent to:

```go
package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHelloHandler(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/", nil)
    recorder := httptest.NewRecorder()

    helloHandler(recorder, req)

    if recorder.Code != http.StatusOK {
        t.Errorf(
            "Expected status %d, got %d",
            http.StatusOK,
            recorder.Code,
        )
    }

    expected := "Hello from Docker Multi-stage Build Lab!\n"

    if recorder.Body.String() != expected {
        t.Errorf(
            "Expected body %q, got %q",
            expected,
            recorder.Body.String(),
        )
    }
}
```

This listing documents the implemented test logic.

Formatting and local variable names may differ from
the exact committed source file.

The authoritative implementation remains available
in main_test.go in the Git repository.

### 25.4. Go Testing Package

```go
import "testing"
```

The testing package provides Go's standard automated
testing functionality.

A test function follows the naming convention:

```go
func TestSomething(t *testing.T)
```

The Test prefix allows the Go test runner to identify
the function as a test.

The testing.T object provides methods for reporting
test results and failures.

### 25.5. HTTP Test Utilities

```go
import "net/http/httptest"
```

The httptest package provides utilities for testing
HTTP applications.

It allows the application handler to be exercised
without starting a network-accessible HTTP server.

### 25.6. Test Request Creation

```go
req := httptest.NewRequest(http.MethodGet, "/", nil)
```

This creates a test HTTP request.

The request uses:

- HTTP method GET.
- Request path /.
- No request body.

The request is passed directly to the handler.

### 25.7. Response Recorder

```go
recorder := httptest.NewRecorder()
```

The response recorder implements the HTTP response
writer interface.

It records the response generated by the handler.

The recorded response can subsequently be inspected
by the test.

Relevant properties include:

- HTTP status code.
- HTTP response body.
- Response headers.

### 25.8. Direct Handler Invocation

```go
helloHandler(recorder, req)
```

This directly invokes the application handler.

The response is written into the test recorder.

No real network connection is required.

This keeps the unit test focused on the handler
behavior rather than server startup or networking.

### 25.9. HTTP Status Validation

```go
if recorder.Code != http.StatusOK {
    t.Errorf(
        "Expected status %d, got %d",
        http.StatusOK,
        recorder.Code,
    )
}
```

The expected status is HTTP 200 OK.

The comparison uses the named Go constant
http.StatusOK instead of a manually entered number.

If the recorded status differs from the expected
status, the test reports an error.

### 25.10. HTTP Response Body Validation

```go
expected := "Hello from Docker Multi-stage Build Lab!\n"
```

The expected response includes a newline character.

The newline is produced by fmt.Fprintln in the
application handler.

The test compares the exact response body:

```go
if recorder.Body.String() != expected {
    t.Errorf(
        "Expected body %q, got %q",
        expected,
        recorder.Body.String(),
    )
}
```

The %q formatting directive displays a quoted
representation of the string.

This makes whitespace and newline differences
easier to identify in test output.

### 25.11. Error Reporting

The t.Errorf method records a test failure and
continues executing the current test function.

This allows multiple validation errors to be
reported during one test execution.

A test using t.Errorf is considered unsuccessful
even if the remaining statements execute.

The Go test command returns a non-zero exit status
when the test suite fails.

That exit status is later used by GitHub Actions
to determine whether the CI step succeeded.

## 26. Local Containerized Unit Test Execution

### 26.1. Test Command

The application unit tests were executed locally
using the containerized Go toolchain.

```bash
docker run --rm \
  --mount "type=bind,source=$(pwd)/docker/multistage-lab,target=/app,readonly" \
  --workdir /app \
  golang:1.27.4-alpine \
  go test -v -count=1 ./...
```

The command was executed from the repository root.

### 26.2. Temporary Container Lifecycle

```bash
docker run --rm
```

The command creates a temporary test container.

The --rm option removes the container after the
test process exits.

The test image itself remains available in the
local Docker image store.

This avoids accumulating stopped test containers.

### 26.3. Bind Mount Configuration

```bash
--mount "type=bind,source=$(pwd)/docker/multistage-lab,target=/app,readonly"
```

The mount configuration exposes the local application
source code inside the test container.

The mount type is bind.

A bind mount connects a host filesystem path to a
container filesystem path.

The source is:

```text
$(pwd)/docker/multistage-lab
```

The pwd command returns the current working directory.

Bash command substitution inserts that directory
into the mount source path.

The target is:

```text
/app
```

The application files become accessible inside the
container through that directory.

### 26.4. Read-Only Source Mount

The readonly option prevents the test container
from modifying the mounted application source files.

The tests can read the application source code.

They cannot write changes back through the
read-only bind mount.

This provides a useful separation between the
source code and the temporary test environment.

The container can still use writable locations
outside the read-only mount for its own operations.

### 26.5. Container Working Directory

```bash
--workdir /app
```

This sets the working directory inside the
test container.

The Go test command therefore executes from the
mounted application directory.

The host working directory and container working
directory are separate filesystem concepts.

### 26.6. Go Test Command

```bash
go test -v -count=1 ./...
```

Command explanation:

- go test executes Go tests.
- -v enables verbose test output.
- -count=1 disables reuse of cached test results
  for this execution.
- ./... selects the current package and matching
  descendant packages.

The -count=1 option ensures that the test suite
is executed rather than simply returning a
previous cached successful result.

This is different from Docker image layer caching.

### 26.7. Successful Local Test

The initial local test execution succeeded.

The observed result included:

```text
=== RUN   TestHelloHandler
--- PASS: TestHelloHandler (0.00s)
PASS
```

The reported package execution time was approximately:

```text
0.003s
```

This established that the refactored handler returned
the expected status and response body.

### 26.8. Shell Exit Status

The test command exit status was inspected.

```bash
echo "Test exit code: $?"
```

The special Bash parameter $? contains the exit
status of the most recently completed command.

The command must be executed immediately after
the command whose status is being inspected.

Observed successful result:

```text
Test exit code: 0
```

An exit status of zero conventionally indicates
successful command execution.

A non-zero exit status indicates an unsuccessful
execution or another command-specific condition.

GitHub Actions uses shell command exit statuses
when determining step success or failure.

## 27. Controlled Local Unit Test Failure

### 27.1. Negative Test Objective

A successful test demonstrates that the expected
application behavior passes the validation.

It does not independently establish that the test
will detect incorrect behavior.

A controlled application modification was introduced
to validate the failure path.

### 27.2. Intentional Application Modification

The expected application response was temporarily
replaced.

```bash
sed -i \
  's/Hello from Docker Multi-stage Build Lab!/Broken application response!/' \
  docker/multistage-lab/main.go
```

Command explanation:

- sed performs text processing.
- -i modifies the selected file in place.
- s performs a substitution.
- The first string identifies the original text.
- The second string defines the replacement text.
- main.go is the file being modified.

The unit test itself was not modified.

The application response was intentionally made
inconsistent with the test expectation.

This command describes a historical negative test.

It must not be executed against the completed
application unless intentionally repeating the test
in a controlled environment.

### 27.3. Negative Test Execution

The same containerized unit test command was executed.

```bash
docker run --rm \
  --mount "type=bind,source=$(pwd)/docker/multistage-lab,target=/app,readonly" \
  --workdir /app \
  golang:1.27.4-alpine \
  go test -v -count=1 ./...

echo "Test exit code: $?"
```

The test detected the incorrect response.

The expected response was:

```text
Hello from Docker Multi-stage Build Lab!\n
```

The actual response was:

```text
Broken application response!\n
```

The test reported a failure.

Observed exit status:

```text
Test exit code: 1
```

This established that the test detected the intentional
application behavior change.

### 27.4. Application Restoration

The original response was restored.

```bash
sed -i \
  's/Broken application response!/Hello from Docker Multi-stage Build Lab!/' \
  docker/multistage-lab/main.go
```

A targeted reverse substitution was used.

This preserved the newly introduced named handler
and other intentional application changes.

Restoring the entire file from the previous Git
commit at that point could have removed the
uncommitted application refactoring.

### 27.5. Successful Test After Restoration

The unit tests were executed again.

```bash
docker run --rm \
  --mount "type=bind,source=$(pwd)/docker/multistage-lab,target=/app,readonly" \
  --workdir /app \
  golang:1.27.4-alpine \
  go test -v -count=1 ./...

echo "Test exit code: $?"
```

The test passed again.

The exit status returned to zero.

The complete local validation sequence was:

```text
Correct application
    |
    v
Unit test passes
    |
    v
Intentional incorrect response
    |
    v
Unit test fails
    |
    v
Restore original response
    |
    v
Unit test passes again
```

This demonstrated both positive and negative
application validation behavior.

### 27.6. Unit Test Scope

The unit test validated the HTTP handler directly.

It did not independently validate:

- Docker image construction.
- Container startup.
- Network port publishing.
- Container health checks.
- Runtime filesystem restrictions.
- Application process privileges.
- Vulnerability scanning results.

These concerns were addressed through additional
pipeline validation stages.

## 28. Application Changes and Git Version Control

### 28.1. Application Change Inspection

The application changes were inspected before committing.

```bash
git --no-pager diff -- docker/multistage-lab/main.go

git status

git diff --check
```

Command explanation:

- git diff displays unstaged tracked file changes.
- --no-pager prevents Git from opening an interactive pager.
- -- separates command options from the file path.
- git status displays tracked and untracked changes.
- git diff --check identifies whitespace problems.

The newly created main_test.go file was initially
an untracked file.

Ordinary git diff does not display the full content
of untracked files.

The file was included in the staged changes before
the commit was created.

### 28.2. Application File Staging

```bash
git add \
  docker/multistage-lab/main.go \
  docker/multistage-lab/main_test.go
```

The command stages the application refactoring
and the new unit test.

Only the intended application files were selected.

### 28.3. Staged Change Validation

```bash
git diff --cached --check

git diff --cached --stat
```

The --cached option selects staged changes.

This allows the exact content intended for the
next commit to be inspected.

The staged change summary contained:

```text
31 insertions
3 deletions
```

### 28.4. Application Commit

The application changes were committed as:

```bash
git commit -m "test(docker): refactor HTTP handler and add Go unit tests"
```

The resulting commit was:

```text
d38d182
```

The commit introduced the named HTTP handler
and automated application unit test.

### 28.5. Repository Synchronization

```bash
git push origin main

git status

git log -1 --oneline
```

Command explanation:

- git push uploads local commits to the remote repository.
- origin identifies the configured remote repository.
- main identifies the target branch.
- git status verifies the local working tree state.
- git log -1 displays the most recent commit.

The application changes became available for
GitHub Actions execution.

## 29. Initial Docker CI Workflow

### 29.1. Workflow File

The main Docker CI/CD workflow was created in:

```text
.github/workflows/docker-ci-cd.yml
```

The initial implementation focused on:

- Workflow triggers.
- Repository permissions.
- CI runner configuration.
- Source code checkout.
- Automated Go unit testing.

Additional steps were introduced incrementally.

This allowed each major pipeline capability to be
validated before introducing the next capability.

### 29.2. Initial Workflow Structure

The initial workflow structure was equivalent to:

```yaml
name: Docker CI/CD Pipeline

on:
  workflow_dispatch:

  push:
    branches:
      - main
    paths:
      - 'docker/multistage-lab/**'
      - '.github/workflows/docker-ci-cd.yml'

  pull_request:
    branches:
      - main
    paths:
      - 'docker/multistage-lab/**'
      - '.github/workflows/docker-ci-cd.yml'

permissions:
  contents: read

jobs:
  ci:
    name: Continuous Integration
    runs-on: ubuntu-latest

    steps:
      - name: Checkout source code
        uses: actions/checkout@v6

      - name: Run Go unit tests
        run: |
          docker run --rm \
            --mount "type=bind,source=${GITHUB_WORKSPACE}/docker/multistage-lab,target=/app,readonly" \
            --workdir /app \
            golang:1.27.4-alpine \
            go test -v -count=1 ./...
```

This listing represents the initial unit testing stage.

The final workflow contains additional steps and
uses the remediated Go toolchain version.

### 29.3. Source Code Checkout

```yaml
- name: Checkout source code
  uses: actions/checkout@v6
```

The checkout action retrieves the repository content
into the runner workspace.

The runner does not automatically contain the
application source files before checkout.

The action prepares the repository content for
subsequent testing and Docker build operations.

### 29.4. GitHub Workspace

The GitHub Actions unit test uses:

```bash
${GITHUB_WORKSPACE}
```

GITHUB_WORKSPACE is an environment variable
provided by GitHub Actions.

It identifies the runner workspace associated
with the repository.

The local test command used:

```bash
$(pwd)
```

The CI command instead used the explicit
GitHub-provided workspace location.

This avoids relying solely on the current shell
working directory.

### 29.5. CI Unit Test Mount

The CI bind mount was:

```bash
--mount "type=bind,source=${GITHUB_WORKSPACE}/docker/multistage-lab,target=/app,readonly"
```

The application files checked out by GitHub Actions
were exposed to the temporary Go test container.

The source mount remained read-only.

The unit test command was otherwise equivalent
to the locally validated command.

### 29.6. Initial Workflow Commit

The initial workflow was committed as:

```text
ee1b858 ci(docker): add GitHub Actions unit testing pipeline
```

This introduced automated application unit testing
through GitHub Actions.

### 29.7. First Automated CI Execution

The first automated CI execution completed successfully.

Observed execution details included:

| Operation | Approximate duration |
|---|---|
| Complete workflow execution | 30 seconds |
| Repository checkout | 1 second |
| Unit testing step | 26 seconds |
| Go package test execution | 0.002 seconds |

The unit testing step included the time required
to retrieve the Go toolchain image.

The application test itself executed much faster
than the complete Docker-based test step.

### 29.8. Toolchain Image Retrieval in CI

The GitHub-hosted runner retrieved the selected
Go toolchain image.

The observed image pull digest was:

```text
sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280
```

The image was referenced using its versioned tag.

The digest was reported by the registry operation.

The workflow did not explicitly pin that digest.

### 29.9. First CI Milestone

The first successful CI execution established that:

- The workflow trigger was functional.
- The GitHub-hosted runner was available.
- Repository checkout was successful.
- Docker was available on the runner.
- The Go toolchain image could be retrieved.
- Application source mounting was successful.
- The automated unit test passed.

At this stage, the workflow did not yet build
or publish the production application image.

## 30. Automated Production Docker Image Build

### 30.1. Build Stage Objective

The next CI stage introduced automated production
Docker image construction.

The image needed to be built from the same
repository source code validated by the unit test.

The existing production Dockerfile was reused.

The workflow did not use a previously built local
application image from the developer workstation.

### 30.2. Production Dockerfile Selection

The selected Dockerfile was:

```text
docker/multistage-lab/Dockerfile.production
```

This Dockerfile contained the production-oriented
configuration developed during previous lessons.

Its relevant properties included:

- Multi-stage application building.
- A dedicated Go builder stage.
- A smaller Alpine runtime stage.
- Operating system package upgrades.
- A dedicated non-root user.
- An application working directory.
- A compiled application binary.
- Container health check configuration.
- A defined application startup command.

### 30.3. Final Production Dockerfile

The final Dockerfile after the subsequent Go
security remediation was equivalent to:

```dockerfile
FROM golang:1.27.5-alpine AS builder

WORKDIR /app

COPY go.mod main.go ./

RUN CGO_ENABLED=0 go build -trimpath -o server .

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

The initial automated build used Go 1.27.4.

The Go version was later updated to 1.27.5 after
the security scanning stage identified vulnerabilities.

This listing documents the final Dockerfile behavior.

The repository file remains the authoritative source
for its exact formatting and comments.

### 30.4. Builder Stage

```dockerfile
FROM golang:1.27.5-alpine AS builder
```

The first stage provides the Go compiler and
development toolchain.

The builder name allows subsequent Dockerfile
instructions to reference this stage.

The Go compiler is needed during image construction.

It is not required in the final runtime image.

### 30.5. Application Build Directory

```dockerfile
WORKDIR /app
```

This establishes the working directory inside
the builder stage.

Subsequent relative file paths and commands
operate from this directory.

### 30.6. Application Source Copy

```dockerfile
COPY go.mod main.go ./
```

The instruction copies the application module
definition and application source file into
the builder stage.

The unit test file is not explicitly copied.

The unit tests are executed separately in the
CI testing step.

This application does not require the test source
file in the production image.

### 30.7. Go Compilation

```dockerfile
RUN CGO_ENABLED=0 go build -trimpath -o server .
```

Command explanation:

- CGO_ENABLED=0 disables CGO for the build.
- go build compiles the Go application.
- -trimpath removes filesystem path information
  from the resulting build output where applicable.
- -o server defines the output executable name.
- . selects the current package.

The result is an application executable named server.

Disabling CGO simplifies the runtime dependency
requirements for this application.

The application binary can be copied into the
smaller runtime stage.

### 30.8. Runtime Base Image

```dockerfile
FROM alpine:3.24.4
```

The second stage starts from an Alpine Linux
runtime image.

The final image does not inherit the entire
Go builder filesystem.

This reduces unnecessary development tools and
runtime image size.

### 30.9. Operating System Package Upgrade

```dockerfile
RUN apk upgrade --no-cache
```

The apk package manager is used by Alpine Linux.

The upgrade command updates installed packages
using the available package repositories.

The --no-cache option avoids retaining the
ordinary package index cache.

This instruction can introduce updated security
patches into the runtime image.

However, its results depend on the package
repository content available at build time.

It does not guarantee reproducible builds.

It also cannot update vulnerabilities embedded
inside an already compiled Go application binary.

### 30.10. Dedicated Application Group

```dockerfile
RUN addgroup -S -g 10001 appgroup
```

The command creates a dedicated system group.

The selected group identifier is 10001.

The group is used by the non-root application user.

### 30.11. Dedicated Application User

```dockerfile
adduser -S -D -H -u 10001 -G appgroup appuser
```

Command explanation:

- -S creates a system user.
- -D avoids assigning a password.
- -H avoids creating a home directory.
- -u 10001 assigns the numeric user identifier.
- -G appgroup assigns the selected group.
- appuser identifies the application user.

The user exists specifically for application
runtime execution.

### 30.12. Copying the Compiled Binary

```dockerfile
COPY --from=builder /app/server ./server
```

The --from option identifies the previous
Docker build stage.

Only the compiled application binary is copied
from the builder stage.

The complete Go compiler and development
environment are not copied.

This is the central image optimization mechanism
of the multi-stage Docker build.

### 30.13. Non-Root Runtime Identity

```dockerfile
USER 10001:10001
```

This configures the default runtime user
and group identifiers.

The application is intended to execute using
the dedicated non-root identity.

The numeric configuration also makes the expected
runtime identity explicit.

This does not prevent an authorized Docker
operator from overriding the user at runtime.

The image configuration is one security control
within the larger runtime environment.

### 30.14. Exposed Port Metadata

```dockerfile
EXPOSE 8080
```

The EXPOSE instruction documents the intended
application listening port.

It does not independently publish the port
on the Docker host.

Host port publishing requires runtime configuration
such as the docker run -p option.

### 30.15. Health Check Configuration

```dockerfile
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q --spider http://127.0.0.1:8080/ || exit 1
```

The health check periodically tests whether the
application HTTP endpoint is reachable.

Its configuration includes:

| Parameter | Value |
|---|---|
| Interval | 10 seconds |
| Timeout | 3 seconds |
| Start period | 5 seconds |
| Retries | 3 |

The wget command checks the local HTTP endpoint.

The -q option suppresses ordinary output.

The --spider option checks the resource without
performing a normal file download.

The shell expression:

```bash
|| exit 1
```

returns a failure status when wget fails.

This expression belongs to the container health
check command.

It is not a standalone instruction to execute
in the developer's interactive shell.

### 30.16. Application Startup Command

```dockerfile
CMD ["./server"]
```

The CMD instruction defines the default
container startup command.

The JSON array uses Docker's exec form.

The application executable is started directly
rather than through an unnecessary shell wrapper.

The image does not explicitly define a separate
ENTRYPOINT instruction.

This became relevant during image metadata
inspection.

## 31. CI Docker Build Implementation

### 31.1. Build Step

The automated production image build was introduced
using the following workflow step:

```yaml
- name: Build production Docker image
  run: |
    docker build \
      --pull \
      --file docker/multistage-lab/Dockerfile.production \
      --tag devops-go:ci \
      docker/multistage-lab
```

The step executes after successful application
unit testing.

### 31.2. Docker Build Command

```bash
docker build
```

The command instructs Docker to construct an image
using a Dockerfile and build context.

The resulting image is stored in the Docker
environment of the current runner.

### 31.3. Base Image Retrieval

```bash
--pull
```

This option instructs Docker to attempt to retrieve
newer versions of the referenced base images.

It helps avoid relying exclusively on stale local
base image content.

It does not guarantee that the resulting image
contains no vulnerabilities.

It also does not disable all Docker build caching.

The --no-cache option was not part of this
automated build command.

### 31.4. Dockerfile Path

```bash
--file docker/multistage-lab/Dockerfile.production
```

The --file option selects the specific Dockerfile
used for the build.

This is necessary because the application directory
contains multiple Dockerfile variants.

The CI pipeline intentionally selects the
production configuration.

### 31.5. Temporary CI Image Tag

```bash
--tag devops-go:ci
```

The resulting image receives the local reference:

```text
devops-go:ci
```

This is a temporary image reference used during
the CI validation process.

The image is subsequently inspected, started,
tested and scanned using this reference.

It is later assigned a Git SHA-based registry
reference.

The ci tag is not the final published version tag.

### 31.6. Build Context

```bash
docker/multistage-lab
```

The final argument identifies the Docker build
context directory.

The build context defines the filesystem content
available to Dockerfile COPY and ADD instructions.

The existing .dockerignore file restricts which
files are included in the build context.

The Dockerfile path and build context are separate
arguments.

### 31.7. Build Context Efficiency

The first automated production build reported
approximately:

```text
Build context: 464 bytes
Dockerfile transfer: 614 bytes
.dockerignore transfer: 61 bytes
```

These values describe the reported transfer sizes
during that particular build.

The small application and existing build context
configuration reduced unnecessary data transfer.

The values should not be interpreted as the total
size of the resulting Docker image.

### 31.8. Build Step Commit

The build step was committed as:

```text
9f30ec1 ci(docker): add automated production image build
```

The commit extended the existing unit testing
workflow with production image construction.

### 31.9. Successful Automated Build

The second CI execution completed the unit tests
and production image build successfully.

Observed durations included:

| Operation | Approximate duration |
|---|---|
| Go package unit test | 0.002 seconds |
| Production image build | 14 seconds |
| Go application compilation | 11.9 seconds |
| Alpine package upgrade | 1.5 seconds |

The individual build operations do not necessarily
execute strictly sequentially.

BuildKit can execute independent build operations
concurrently.

### 31.10. BuildKit Execution

Docker BuildKit processed the multi-stage build.

The builder stage and runtime stage contained
operations that could be prepared independently.

The runtime stage depended on the completed
application binary when executing COPY --from.

BuildKit constructed the dependency graph
required to produce the final image.

The build logs showed image export operations,
including manifest and configuration generation.

Attestation-related export operations were also
visible.

Those attestations were not separately inspected
or cryptographically verified during this stage.

### 31.11. Observed Base Image References

The initial Go toolchain image pull reported:

```text
sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280
```

The Alpine runtime base image pull reported:

```text
sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
```

These digests describe the observed registry
content during the execution.

The Dockerfile continued to use versioned tags.

The digests were not inserted into the Dockerfile
as immutable base image references.

## 32. Runtime Operating System Package Updates

### 32.1. Observed Package Upgrade Operation

The automated Docker build executed:

```dockerfile
RUN apk upgrade --no-cache
```

The operation upgraded several installed Alpine
Linux packages.

The observed package updates included:

| Package | Previous version | Updated version |
|---|---|---|
| libapk | 3.0.9-r0 | 3.0.12-r0 |
| apk-tools | 3.0.9-r0 | 3.0.12-r0 |
| busybox | 1.37.0-r31 | 1.37.0-r34 |
| busybox-binsh | 1.37.0-r31 | 1.37.0-r34 |
| ssl_client | 1.37.0-r31 | 1.37.0-r34 |
| libcrypto3 | 3.5.9-r0 | 3.5.10-r0 |
| libssl3 | 3.5.9-r0 | 3.5.10-r0 |
| zlib | 1.3.2-r1 | 1.4-r0 |

These versions were observed during the particular
CI build execution.

Future executions may retrieve different versions.

### 32.2. Runtime Package Inventory

The package manager reported approximately:

```text
8236 KiB in 16 packages
```

This value represents the package manager's
reported installed package footprint.

It does not include every component of the
complete Docker image.

The compiled Go application binary and other
image content contribute to the final image size.

### 32.3. Security Implications

Updating the runtime operating system packages
can remediate vulnerabilities in those packages.

However, the application binary can contain
its own compiled dependencies.

A Go standard library vulnerability may remain
present even when all Alpine packages have been
updated.

The subsequent Trivy scanning stage demonstrated
this distinction in practice.

## 33. Docker Image Inspection

### 33.1. Inspection Objective

A successful Docker build establishes that Docker
constructed an image.

It does not automatically establish that the
resulting image contains the intended configuration.

An inspection step was introduced to display
important production image metadata.

The inspected properties included:

- Image identifier.
- Operating system.
- CPU architecture.
- Image size.
- Configured runtime user.
- Entrypoint.
- Default command.
- Health check configuration.

### 33.2. Image Listing

The image was listed using:

```bash
docker image ls devops-go:ci
```

The listing provides a human-readable summary
of the selected image.

It can include:

- Image repository and tag.
- Short image identifier.
- Disk usage.
- Content size.

The exact columns depend on the Docker version
and image storage implementation.

### 33.3. Image Metadata Inspection

Docker image inspection retrieves structured
metadata about a locally available image.

```bash
docker image inspect devops-go:ci
```

The complete result is a JSON document.

The CI pipeline selected individual properties
using Docker formatting expressions.

This reduced unnecessary output in the workflow logs.

### 33.4. Docker Format Expressions

Docker supports Go template expressions through
the --format option.

For example:

```bash
docker image inspect \
  --format '{{.Id}}' \
  devops-go:ci
```

The expression selects the image identifier.

Another example is:

```bash
docker image inspect \
  --format '{{.Config.User}}' \
  devops-go:ci
```

This selects the configured default runtime user.

These commands inspect image metadata.

They do not start a container.

### 33.5. Image Inspection Step

The implemented inspection logic selected
the following properties:

```bash
docker image ls devops-go:ci

docker image inspect --format 'ID: {{.Id}}' devops-go:ci

docker image inspect --format 'OS: {{.Os}}' devops-go:ci

docker image inspect --format 'Architecture: {{.Architecture}}' devops-go:ci

docker image inspect --format 'Size: {{.Size}}' devops-go:ci

docker image inspect --format 'User: {{.Config.User}}' devops-go:ci

docker image inspect \
  --format 'Entrypoint: {{json (index .Config "Entrypoint")}}' \
  devops-go:ci

docker image inspect \
  --format 'Command: {{json .Config.Cmd}}' \
  devops-go:ci

docker image inspect \
  --format 'Healthcheck: {{json .Config.Healthcheck}}' \
  devops-go:ci
```

This listing represents the final inspection logic.

The exact workflow step formatting is retained
in docker-ci-cd.yml.

### 33.6. Image Identifier

```text
{{.Id}}
```

The image identifier identifies the local
Docker image configuration.

It is normally represented using a SHA256
digest value.

The identifier is subsequently used to verify
that image tagging and artifact loading preserve
the expected image identity.

A local image identifier is conceptually different
from a registry manifest digest.

These identifiers must not be treated as
universally interchangeable.

### 33.7. Operating System and Architecture

```text
{{.Os}}
{{.Architecture}}
```

These properties identify the target operating
system and CPU architecture of the image.

The observed production image used:

```text
Operating system: linux
Architecture: amd64
```

The workflow built and validated a single-platform
image in the selected runner environment.

A multi-platform production image was not
implemented during this lesson.

### 33.8. Image Size

```text
{{.Size}}
```

This property returns the image size reported
by Docker inspection.

The value is expressed in bytes.

Docker image listing may report different
size metrics, including disk usage and content size.

Those values should not automatically be compared
as though they describe identical storage properties.

### 33.9. Configured Runtime User

```text
{{.Config.User}}
```

The observed value was:

```text
10001:10001
```

This confirmed that the image metadata contained
the intended non-root user and group configuration.

The inspection step displayed the value.

It did not independently enforce a specific user
through a separate equality assertion.

The runtime container subsequently used the
image's default configured user.

### 33.10. JSON Formatting Function

The json template function serializes a selected
metadata value as JSON.

For example:

```text
{{json .Config.Cmd}}
```

This produces a readable JSON representation
of the configured command array.

JSON formatting is useful for structured image
configuration properties.

## 34. Image Inspection Failure and Remediation

### 34.1. Initial Inspection Failure

The initial image inspection implementation
used the following expression:

```text
{{json .Config.Entrypoint}}
```

The expression assumed that the Entrypoint key
would be present in the image configuration.

The production Dockerfile did not explicitly
define an ENTRYPOINT instruction.

During CI execution, the selected image metadata
did not contain the expected Entrypoint map key.

The inspection command failed with a template error.

The reported error indicated that the map did
not contain an Entrypoint entry.

### 34.2. Failed Workflow Execution

The affected workflow execution demonstrated
the following behavior:

- Go unit tests succeeded.
- Production Docker image construction succeeded.
- Image inspection failed.
- The subsequent smoke test was skipped.

Observed durations included:

| Operation | Approximate duration |
|---|---|
| CI job | 45 seconds |
| Go unit testing step | 23 seconds |
| Docker image build | 16 seconds |
| Image inspection failure | Less than 1 second |

The failed inspection command returned a
non-zero exit status.

GitHub Actions marked the step as failed.

The remaining ordinary CI steps did not execute.

### 34.3. Failure Cause

The failure was caused by the inspection logic.

It was not caused by:

- An unsuccessful Go application build.
- An unsuccessful Docker image build.
- An application runtime failure.
- An Azure authentication failure.
- A vulnerability scanning failure.

The inspection expression incorrectly assumed
that an optional image metadata property was
always present.

This was a pipeline implementation defect.

### 34.4. Safe Optional Property Access

The expression was changed to:

```text
{{json (index .Config "Entrypoint")}}
```

The index function accesses the selected
configuration map entry.

For the inspected image, the missing optional
entry produced a value that could be serialized
as JSON null.

This avoided the original direct field
access failure.

### 34.5. Workflow Remediation Command

The workflow was updated using:

```bash
sed -i \
  's/{{json .Config.Entrypoint}}/{{json (index .Config "Entrypoint")}}/' \
  .github/workflows/docker-ci-cd.yml
```

The command replaced the problematic template
expression with the corrected expression.

The Dockerfile itself did not require an
ENTRYPOINT instruction merely to satisfy
the inspection command.

The pipeline was corrected to accommodate
the valid image configuration.

### 34.6. Remediation Commit

The inspection correction was committed as:

```text
5c03340
```

The updated workflow was pushed to GitHub
and executed again.

### 34.7. Successful Image Inspection

The corrected inspection step completed successfully.

The observed image identifier was:

```text
sha256:3339009a8c5d0684e71031f6856a606856a37c317d3fe30676b3bfad25a5c859
```

The observed metadata included:

| Property | Value |
|---|---|
| Operating system | linux |
| Architecture | amd64 |
| Inspect size | 12032469 bytes |
| Reported disk usage | 37.4 MB |
| Reported content size | 12 MB |
| Runtime user | 10001:10001 |
| Entrypoint | null |
| Default command | ["./server"] |

The image listing and inspection commands
reported different size-related metrics.

The values were retained as observed rather
than interpreted as directly equivalent measurements.

### 34.8. Entrypoint and Command

The inspected Entrypoint value was:

```json
null
```

The inspected command value was:

```json
["./server"]
```

This was consistent with the production
Dockerfile defining CMD without an explicit
ENTRYPOINT instruction.

The absence of an explicit ENTRYPOINT did
not prevent the application container from
starting successfully.

### 34.9. Health Check Metadata

The inspected health check configuration
was equivalent to:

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

Docker represented the time-based values
using nanoseconds.

The corresponding human-readable values were:

| Property | Nanoseconds | Seconds |
|---|---:|---:|
| Interval | 10000000000 | 10 |
| Timeout | 3000000000 | 3 |
| StartPeriod | 5000000000 | 5 |

One second contains one billion nanoseconds.

The inspected values matched the intended
Dockerfile health check configuration.

### 34.10. Inspection Versus Enforcement

The inspection step successfully displayed
the selected metadata.

It did not contain explicit assertions for
every displayed property.

For example, the step displayed the configured
user but did not separately compare it against
the expected value 10001:10001.

A production policy validation stage could
introduce explicit metadata assertions.

This distinction is important because displaying
a property and enforcing a property are
different operations.

## 35. Container Runtime Smoke Testing

### 35.1. Smoke Test Objective

A smoke test is a limited runtime validation
designed to establish that the application
can start and provide its basic functionality.

The Docker CI smoke test validated:

- Container startup.
- Application health status.
- HTTP endpoint accessibility.
- Expected application response.
- Execution under the selected runtime restrictions.
- Temporary container cleanup.

The smoke test was not intended to provide
complete application integration testing.

### 35.2. Unit Test Versus Smoke Test

| Property | Unit test | Container smoke test |
|---|---|---|
| Tests application handler | Yes | Indirectly |
| Starts production container | No | Yes |
| Uses Docker image runtime | No | Yes |
| Uses actual HTTP connection | No | Yes |
| Checks container health | No | Yes |
| Checks response content | Yes | Yes |
| Requires published host port | No | Yes |

The unit test validates the handler directly.

The smoke test validates the built application
inside its production Docker image.

Both tests provide useful but different evidence.

### 35.3. Smoke Test Implementation

The implemented smoke test logic was equivalent
to the following Bash script:

```bash
CONTAINER_NAME="devops-go-ci-test"

cleanup() {
  docker logs "$CONTAINER_NAME" || true
  docker rm -f "$CONTAINER_NAME" || true
}

trap cleanup EXIT

docker run -d \
  --name "$CONTAINER_NAME" \
  --cpus=0.5 \
  --memory=128m \
  --memory-swap=128m \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=16m \
  --cap-drop=ALL \
  --security-opt=no-new-privileges:true \
  -p 127.0.0.1:8080:8080 \
  devops-go:ci

for attempt in $(seq 1 15); do
  HEALTH_STATUS=$(docker inspect \
    --format '{{.State.Health.Status}}' \
    "$CONTAINER_NAME")

  echo "Health status: $HEALTH_STATUS"

  if [ "$HEALTH_STATUS" = "healthy" ]; then
    break
  fi

  sleep 2
done

if [ "$HEALTH_STATUS" != "healthy" ]; then
  echo "Container failed to become healthy"
  exit 1
fi

RESPONSE=$(curl \
  --fail \
  --silent \
  --show-error \
  --max-time 5 \
  http://127.0.0.1:8080/)

EXPECTED="Hello from Docker Multi-stage Build Lab!"

echo "Expected response: $EXPECTED"
echo "Actual response: $RESPONSE"

if [ "$RESPONSE" != "$EXPECTED" ]; then
  echo "Smoke test failed"
  exit 1
fi

echo "Smoke test passed"
```

This listing documents the smoke test behavior.

Exact output messages and formatting may differ
from the committed workflow.

The script is intended to execute inside a
GitHub Actions CI step.

The exit 1 statements deliberately terminate
that script when validation fails.

They are not standalone interactive shell commands.

### 35.4. Container Name Variable

```bash
CONTAINER_NAME="devops-go-ci-test"
```

The variable defines a consistent name for
the temporary smoke test container.

The same name is used during:

- Container creation.
- Health status inspection.
- Log retrieval.
- Container cleanup.

Using a variable avoids repeating the literal
container name throughout the script.

### 35.5. Detached Container Execution

```bash
docker run -d
```

The -d option starts the container in
detached mode.

The application process runs in the background.

The CI shell remains available to execute
health checks and HTTP validation commands.

Without detached execution, the shell would
normally remain attached to the running
application process.

## 36. Smoke Test Runtime Security Configuration

### 36.1. Runtime Security Objective

The smoke test reused runtime security concepts
introduced during earlier Docker lessons.

The application needed to start successfully
under restrictive container runtime settings.

These settings reduced unnecessary runtime
privileges and resource availability.

### 36.2. CPU Limit

```bash
--cpus=0.5
```

This limits the container's CPU allocation
to approximately half of one CPU's execution
capacity.

The option constrains CPU usage through
the underlying container resource controls.

It does not necessarily pin the container
to a specific physical CPU core.

The simple HTTP application was expected
to operate within this limit.

### 36.3. Memory Limit

```bash
--memory=128m
```

This sets the container memory limit.

The selected limit was 128 MB as expressed
using Docker's memory unit syntax.

The application was expected to operate
without exceeding the configured limit.

The smoke test did not perform a sustained
memory stress test.

### 36.4. Memory and Swap Limit

```bash
--memory-swap=128m
```

Docker interprets the memory-swap value as
the combined memory and swap allowance.

Setting memory-swap equal to memory prevents
additional swap allowance for the container
when the relevant host controls are supported.

The intended configuration was therefore:

```text
Memory limit: 128m
Additional swap allowance: none
```

The workflow did not independently inspect
the host cgroup implementation or perform
a swap exhaustion test.

### 36.5. Read-Only Root Filesystem

```bash
--read-only
```

This configures the container root filesystem
as read-only.

The application cannot ordinarily modify
files in the container root filesystem.

This reduces the writable filesystem surface
available to the application.

Additional writable mounts can still be
provided where required.

### 36.6. Temporary Filesystem

```bash
--tmpfs /tmp:rw,noexec,nosuid,size=16m
```

This mounts a temporary filesystem at /tmp.

The selected mount options were:

| Option | Purpose |
|---|---|
| rw | Permit reading and writing |
| noexec | Restrict direct executable invocation from the mount |
| nosuid | Ignore set-user-ID and set-group-ID execution semantics |
| size=16m | Limit the temporary filesystem size |

The temporary filesystem provides a limited
writable location while the root filesystem
remains read-only.

The temporary content is not intended to
persist after the container is removed.

The noexec option is not a complete guarantee
that arbitrary code can never be interpreted
from files stored on the mount.

### 36.7. Linux Capability Removal

```bash
--cap-drop=ALL
```

Linux capabilities divide privileged operations
into separate permission categories.

The option removes the container's configured
Linux capabilities.

The application does not require additional
Linux capabilities for its basic HTTP
server functionality on port 8080.

Dropping unnecessary capabilities reduces
the privilege surface available to the
container process.

### 36.8. Privilege Escalation Restriction

```bash
--security-opt=no-new-privileges:true
```

This enables the no-new-privileges restriction.

The restriction prevents processes from
gaining additional privileges through
subsequent execution mechanisms such as
set-user-ID executables.

It does not replace all other container
security controls.

### 36.9. Non-Root Execution

The smoke test did not override the image's
configured default user.

The production image defined:

```dockerfile
USER 10001:10001
```

The application therefore used the intended
non-root runtime identity.

The image metadata had already been inspected
during the preceding CI step.

The smoke test did not separately execute
an identity inspection command inside the
running container.

### 36.10. Runtime Port Publishing

```bash
-p 127.0.0.1:8080:8080
```

This publishes the container application
port to the runner's loopback interface.

The port mapping consists of:

```text
Host IP: 127.0.0.1
Host port: 8080
Container port: 8080
```

The smoke test can access the application
from the same runner using:

```text
http://127.0.0.1:8080/
```

The loopback binding avoids intentionally
publishing the test endpoint on all runner
network interfaces.

The application listens on port 8080
inside the container.

The host port mapping makes that endpoint
accessible from the runner shell.

### 36.11. Runtime Configuration Versus Image Configuration

The Dockerfile defines image-level configuration.

Examples include:

- Default runtime user.
- Application startup command.
- Exposed port metadata.
- Health check configuration.

The docker run command defines additional
container runtime configuration.

Examples include:

- CPU limit.
- Memory limit.
- Swap allowance.
- Read-only root filesystem.
- Temporary filesystem.
- Capability restrictions.
- Port publishing.

The runtime flags are not automatically
embedded into the image when it is published
to Azure Container Registry.

A future deployment must define equivalent
runtime restrictions through its own
deployment configuration.

This distinction will become particularly
important during Kubernetes deployment.

### 36.12. Runtime Security Validation Scope

The successful smoke test demonstrated that
the application operated with the supplied
runtime restrictions.

The workflow did not independently inspect
every resulting runtime configuration value.

It also did not perform dedicated adversarial
tests of every restriction.

The test established application compatibility
with the selected runtime configuration,
rather than proving complete container isolation.

## 37. Container Health Validation

### 37.1. Startup Timing

A container may require time to initialize
its application process.

Immediately executing an HTTP request after
docker run can produce an unsuccessful result
even when the application would become ready
shortly afterward.

The smoke test therefore waited for the
Docker health status.

### 37.2. Health Status Inspection

```bash
docker inspect \
  --format '{{.State.Health.Status}}' \
  "$CONTAINER_NAME"
```

The command retrieves the current container
health status.

Possible health states include:

- starting
- healthy
- unhealthy

The status is derived from the image's
configured health check and its execution results.

The container must define a health check
for this property to be available.

### 37.3. Health Status Variable

```bash
HEALTH_STATUS=$(docker inspect \
  --format '{{.State.Health.Status}}' \
  "$CONTAINER_NAME")
```

Bash command substitution captures the
inspection command output.

The resulting health status is assigned
to the HEALTH_STATUS variable.

The value can then be evaluated using
a shell conditional expression.

### 37.4. Bounded Polling Loop

```bash
for attempt in $(seq 1 15); do
```

The seq command generates the numbers
from 1 through 15.

The loop performs a bounded number
of health status checks.

This prevents the script from waiting
indefinitely for the application.

### 37.5. Health Status Comparison

```bash
if [ "$HEALTH_STATUS" = "healthy" ]; then
  break
fi
```

The shell condition compares the current
health status with the expected value.

If the container is healthy, break exits
the polling loop.

The remaining unnecessary health checks
are not executed.

### 37.6. Polling Delay

```bash
sleep 2
```

The command pauses execution for two seconds.

The delay prevents continuous rapid polling
of the Docker engine.

With 15 iterations, the loop provides
approximately 30 seconds of polling delay,
plus command execution overhead.

The actual execution can finish earlier
when the container becomes healthy.

### 37.7. Health Validation Failure

After the loop, the health status is checked.

```bash
if [ "$HEALTH_STATUS" != "healthy" ]; then
  echo "Container failed to become healthy"
  exit 1
fi
```

If the container did not reach the expected
health status, the script returns an
unsuccessful exit status.

GitHub Actions marks the smoke test step
as failed.

The subsequent ordinary CI steps are skipped.

### 37.8. Health Check Limitations

A healthy Docker container indicates that
its configured health check has succeeded.

It does not necessarily establish that:

- Every application feature works.
- Every application dependency is available.
- The application response body is correct.
- The application is secure.
- The application can handle production load.

The implemented pipeline therefore performed
an additional HTTP response validation.

## 38. HTTP Smoke Test Validation

### 38.1. HTTP Request

The application endpoint was requested using curl.

```bash
curl \
  --fail \
  --silent \
  --show-error \
  --max-time 5 \
  http://127.0.0.1:8080/
```

The command executes from the GitHub-hosted
runner rather than from inside the application
container.

This validates the published host port and
application response path.

### 38.2. Curl Failure Handling

```bash
--fail
```

This instructs curl to return an unsuccessful
status for HTTP responses generally indicating
client or server errors.

HTTP status codes of 400 or greater normally
produce a curl failure with this option.

The option does not explicitly assert that
the response status is exactly HTTP 200.

The unit test separately validates the exact
expected HTTP status code.

### 38.3. Curl Output Configuration

```bash
--silent
```

This suppresses the ordinary progress meter
and other routine curl output.

```bash
--show-error
```

This allows curl to display error messages
even when silent mode is enabled.

Together, the options keep successful
workflow output concise while retaining
useful error information.

### 38.4. HTTP Request Timeout

```bash
--max-time 5
```

This limits the total curl operation
to approximately five seconds.

The timeout prevents an unresponsive
application endpoint from indefinitely
blocking the CI step.

### 38.5. Response Capture

```bash
RESPONSE=$(curl \
  --fail \
  --silent \
  --show-error \
  --max-time 5 \
  http://127.0.0.1:8080/)
```

The command substitution captures the
HTTP response body.

The response is assigned to the RESPONSE
shell variable.

Bash command substitution removes trailing
newline characters from the captured output.

This behavior is relevant to the subsequent
string comparison.

### 38.6. Expected Response

```bash
EXPECTED="Hello from Docker Multi-stage Build Lab!"
```

The expected response is stored in a
separate shell variable.

Unlike the Go unit test expectation,
this value does not explicitly include
the trailing newline character.

The curl output is captured through
Bash command substitution.

Trailing newline characters are therefore
removed before comparison.

### 38.7. Response Comparison

```bash
if [ "$RESPONSE" != "$EXPECTED" ]; then
  echo "Smoke test failed"
  exit 1
fi
```

The conditional expression compares the
actual response with the expected response.

A mismatch causes the script to terminate
with an unsuccessful exit status.

A successful comparison allows the script
to continue.

### 38.8. Exact Byte Comparison Limitation

The smoke test compares shell string values
after command substitution.

It does not perform an exact byte-for-byte
comparison of the original HTTP response.

Trailing newline differences can be removed
by command substitution.

The Go unit test separately compares the
complete expected response body, including
the newline character.

This provides complementary validation.

## 39. Automatic Smoke Test Cleanup

### 39.1. Cleanup Objective

The smoke test creates a temporary application
container.

That container should not remain running
after the validation step completes.

Cleanup is required after both successful
and unsuccessful test execution.

The implementation used a Bash exit trap.

### 39.2. Cleanup Function

The cleanup function was equivalent to:

```bash
cleanup() {
  docker logs "$CONTAINER_NAME" || true
  docker rm -f "$CONTAINER_NAME" || true
}
```

A Bash function groups related commands
under a reusable name.

The function retrieves application logs
and removes the temporary container.

### 39.3. Container Log Retrieval

```bash
docker logs "$CONTAINER_NAME"
```

The command retrieves the container's
available standard output and standard
error log content.

The logs can provide diagnostic information
about application startup and runtime errors.

The logs are retrieved before the
container is removed.

### 39.4. Forced Container Removal

```bash
docker rm -f "$CONTAINER_NAME"
```

The docker rm command removes a container.

The -f option allows removal of a running
container by forcibly stopping it as needed.

This is appropriate for the dedicated
temporary smoke test container.

The command targets the explicitly named
container rather than removing unrelated
containers from the runner.

### 39.5. Best-Effort Cleanup

The cleanup commands include:

```bash
|| true
```

The logical OR operator executes true
if the preceding command fails.

The true command returns a successful
exit status.

This prevents a failed log retrieval
from stopping the remaining cleanup
operations.

It also prevents an already absent
container from producing an additional
cleanup failure.

The cleanup is therefore best effort.

A cleanup command failure may be visible
in the logs without causing a separate
pipeline failure.

### 39.6. Bash Exit Trap

```bash
trap cleanup EXIT
```

The trap command registers the cleanup
function for the shell EXIT event.

When the script exits normally or through
an explicit exit statement, Bash attempts
to execute the cleanup function.

This is more reliable than placing
cleanup commands only at the end of
the successful execution path.

### 39.7. Cleanup Execution Flow

```mermaid
flowchart TD
    A[Register EXIT trap] --> B[Start temporary container]
    B --> C[Validate container health]
    C --> D{Healthy?}
    D -->|No| E[Exit with failure]
    D -->|Yes| F[Validate HTTP response]
    F --> G{Expected response?}
    G -->|No| E
    G -->|Yes| H[Successful script completion]
    E --> I[Execute cleanup function]
    H --> I
    I --> J[Retrieve container logs]
    J --> K[Remove temporary container]
```

The cleanup function is associated with
script termination rather than only
successful validation.

### 39.8. Cleanup Limitations

An EXIT trap cannot guarantee cleanup
under every possible failure condition.

Examples include abrupt runner termination
or an uncatchable process termination.

The GitHub-hosted runner also provides
an ephemeral execution environment.

The lab validated cleanup after successful
smoke test execution.

A deliberately failing smoke test cleanup
scenario was not separately executed.

## 40. Successful Container Smoke Test

### 40.1. Smoke Test Execution

After correcting the image inspection
template, the CI workflow successfully
executed the container smoke test.

The smoke test duration was approximately:

```text
6 seconds
```

The temporary container was successfully
created and started.

The observed container identifier was:

```text
383d03acb92211d2b54da7e4457f778b42c766e3302a7a796fc30471cbd1d096
```

This identifier described the temporary
container created during that workflow run.

It was not a Docker image identifier.

### 40.2. Observed Health Status Progression

The observed health status progression was:

```text
starting
starting
starting
healthy
```

The container initially reported that
its health check was still starting.

The polling loop continued until the
healthy state was reached.

The loop then exited successfully.

### 40.3. Observed HTTP Response

Expected response:

```text
Hello from Docker Multi-stage Build Lab!
```

Actual response:

```text
Hello from Docker Multi-stage Build Lab!
```

The response comparison succeeded.

The smoke test reported successful
application validation.

### 40.4. Observed Application Logs

The cleanup operation retrieved the
application startup log.

The observed log entry was:

```text
2026/12/17 11:06:56 Server listening on port 8080
```

The startup log was consistent with
the application source code.

The successful health check and HTTP
response provided additional evidence
that the server was operational.

### 40.5. Observed Container Cleanup

The cleanup function removed the
temporary smoke test container.

The Docker removal operation returned
the container name.

This confirmed successful cleanup
during the observed execution.

### 40.6. Successful Runtime Validation Summary

| Validation | Result |
|---|---|
| Production container creation | PASS |
| Application startup | PASS |
| Container health status | Healthy |
| Published HTTP endpoint | Accessible |
| Expected response | Matched |
| Selected runtime restrictions | Application operated successfully |
| Container log retrieval | PASS |
| Temporary container removal | PASS |

The successful smoke test established
that the built image could execute
the application under the selected
runtime configuration.

## 41. CI Pipeline Failure Handling

### 41.1. Shell Exit Status and GitHub Actions

GitHub Actions evaluates the result of
shell-based workflow steps.

An unsuccessful shell command can cause
the current step to fail.

The exact behavior also depends on the
configured shell and its execution options.

The implemented workflow relied on
ordinary failure propagation and explicit
validation failures.

### 41.2. Explicit Validation Failure

The smoke test used explicit failure
statements such as:

```bash
exit 1
```

This terminates the current script with
a non-zero exit status.

GitHub Actions interprets the failed
script execution as an unsuccessful step.

The subsequent ordinary success-dependent
steps do not execute.

### 41.3. Observed Failure Propagation

The image inspection defect provided
a practical example of CI failure
propagation.

The earlier unit testing and build
steps completed successfully.

The inspection command failed.

The smoke test was skipped.

This demonstrated that the pipeline
did not simply continue through every
step regardless of the previous result.

### 41.4. Failure Categories

The implemented CI stages can fail
for different reasons.

| Stage | Example failure |
|---|---|
| Unit testing | Incorrect application response |
| Docker build | Compilation or Dockerfile error |
| Image inspection | Invalid metadata access |
| Container startup | Application process failure |
| Health validation | Container never becomes healthy |
| HTTP smoke test | Unexpected application response |
| Security scanning | Vulnerability policy violation |

Not every failure category was
intentionally reproduced.

The lesson practically observed:

- Local application unit test failure.
- CI image inspection failure.
- A later vulnerability scanning failure.
- A later pull request unit test failure.

The smoke test failure branches were
implemented but not deliberately
executed in a separate negative test.

## 42. CI Implementation Git History

The initial CI implementation was
introduced incrementally.

Relevant commits included:

| Commit | Description |
|---|---|
| d38d182 | Refactor HTTP handler and add Go unit tests |
| ee1b858 | Add GitHub Actions unit testing pipeline |
| 9f30ec1 | Add automated production image build |
| ffda796 | Introduce image inspection and smoke testing |
| 5c03340 | Correct optional Entrypoint metadata inspection |

The incremental commit strategy allowed
each pipeline capability to be reviewed
and validated independently.

The commit history also preserves the
development sequence and remediation
operations.

## 43. Docker CI Pipeline Summary

### 43.1. Implemented Capabilities

The initial CI pipeline successfully
implemented:

- Repository checkout.
- Containerized Go unit testing.
- Automated production Docker builds.
- Production image metadata inspection.
- Optional image metadata handling.
- Container startup validation.
- Runtime security restrictions.
- Bounded health status polling.
- HTTP response validation.
- Automatic container log retrieval.
- Automatic temporary container cleanup.

### 43.2. Practical Validation Results

The following practical validation
activities were completed:

- [x] Go toolchain image retrieval.
- [x] Containerized Go version verification.
- [x] Application handler refactoring.
- [x] Automated Go unit test creation.
- [x] Successful local unit test.
- [x] Intentional local unit test failure.
- [x] Application response restoration.
- [x] Successful unit test after restoration.
- [x] Application changes committed to Git.
- [x] GitHub Actions unit test execution.
- [x] Automated production Docker build.
- [x] Image inspection implementation.
- [x] Image inspection failure investigation.
- [x] Optional metadata inspection remediation.
- [x] Successful image inspection.
- [x] Hardened container runtime execution.
- [x] Container health validation.
- [x] HTTP smoke test validation.
- [x] Temporary container cleanup.

### 43.3. Validation Boundaries

The CI implementation established that
the application could be tested, built
and executed successfully.

The validation did not establish:

- Complete application test coverage.
- Production performance characteristics.
- Complete runtime security isolation.
- Reproducible image construction.
- Absence of all security vulnerabilities.
- Successful deployment to Kubernetes.

Additional security validation was
required before the production image
could be considered eligible for
registry publishing.

### 43.4. Next Implementation Stage

The next stage introduced automated
container vulnerability scanning using
Trivy.

The security scanner was configured
as a mandatory CI security gate.

The scanner identified vulnerabilities
in the compiled Go application.

The pipeline was subsequently remediated
without weakening its configured
vulnerability policy.

Git SHA-based image versioning was
introduced after successful security
validation.


## 44. Automated Container Security Validation

### 44.1. Security Validation Objective

The previous CI stages established that the application
could be tested, compiled, packaged and executed successfully.

However, functional correctness does not establish that
a container image is sufficiently secure.

A container image may contain vulnerabilities in:

- Operating system packages.
- Application dependencies.
- Compiled application libraries.
- Language runtime components.
- Base image components.

An application can operate correctly while containing
known security vulnerabilities.

The next implementation stage therefore introduced
automated container vulnerability scanning.

### 44.2. Security Gate

A security gate is a mandatory validation stage that
prevents an artifact from progressing when a defined
security policy is violated.

The implemented security gate was placed after the
production image build and runtime smoke test.

The resulting CI execution sequence was:

```text
Application unit tests
    |
    v
Production image build
    |
    v
Image metadata inspection
    |
    v
Container smoke test
    |
    v
Vulnerability scanning
    |
    v
Image versioning
    |
    v
Artifact generation
```

The image must satisfy the configured vulnerability
policy before it becomes eligible for delivery.

A security gate is different from an informational
security report.

An informational report may identify vulnerabilities
without preventing subsequent operations.

A mandatory security gate returns an unsuccessful
execution status when its policy is violated.

### 44.3. Security Gate Failure Propagation

```mermaid
flowchart TD
    A[Validated Docker image] --> B[Trivy vulnerability scan]
    B --> C{Security policy satisfied?}
    C -->|Yes| D[Image versioning]
    C -->|No| E[CI failure]
    D --> F[Artifact generation]
    F --> G[Continuous Delivery]
    E --> H[Investigate and remediate]
    H --> I[New Git commit]
    I --> B
```

The diagram represents the intended remediation cycle.

In the actual workflow, a new Git commit triggers
a new complete CI execution rather than only
repeating the vulnerability scan.

The application is tested and rebuilt before the
newly generated image is scanned.

## 45. Trivy Vulnerability Scanner

### 45.1. Scanner Selection

Trivy was selected as the container vulnerability scanner.

Trivy is capable of inspecting container images and
identifying known vulnerabilities in supported operating
system packages and application dependencies.

It can also perform other security scanning operations.

This lesson specifically configured vulnerability
scanning of the production Docker image.

Other Trivy scanner capabilities were outside the
implemented security policy.

### 45.2. Vulnerability Identification

A vulnerability scanner compares information extracted
from an artifact against known vulnerability information.

Relevant information may include:

- Operating system distribution.
- Operating system version.
- Installed package names.
- Installed package versions.
- Application dependency versions.
- Compiled binary metadata.

The scanner uses vulnerability databases and supported
package detection mechanisms to identify known issues.

A scanner cannot guarantee detection of every possible
security vulnerability.

Unknown vulnerabilities, unsupported package formats,
incomplete metadata and database limitations may affect
the scanning result.

### 45.3. CVE Identifiers

CVE stands for Common Vulnerabilities and Exposures.

A CVE identifier provides a standardized reference
for a publicly identified vulnerability.

An example identifier format is:

```text
CVE-YYYY-NNNNN
```

The year is part of the identifier.

It does not necessarily establish the date on which
the affected software was originally released.

The numeric identifier allows vulnerability information
to be referenced consistently across different tools,
vendors and vulnerability databases.

### 45.4. Vulnerability Severity

Vulnerability scanners commonly classify vulnerabilities
using severity categories.

| Severity | General interpretation |
|---|---|
| UNKNOWN | Severity could not be established |
| LOW | Lower assessed security impact |
| MEDIUM | Moderate assessed security impact |
| HIGH | Significant assessed security impact |
| CRITICAL | Very serious assessed security impact |

Severity classifications depend on the vulnerability
information source and its assessment methodology.

Different vulnerability databases or software vendors
may assign different severity classifications.

The implemented CI policy selected HIGH and CRITICAL
vulnerabilities.

### 45.5. Severity Versus Exploitability

A vulnerability severity classification does not
independently establish that the vulnerability is
exploitable in a particular application deployment.

Actual risk can depend on:

- Application behavior.
- Network exposure.
- Runtime privileges.
- Vulnerable code paths.
- Configuration.
- Available mitigations.
- Attacker prerequisites.

The lab intentionally used a straightforward severity-based
security policy.

A more advanced production security process could combine
severity information with application-specific risk analysis.

## 46. Local Trivy Environment Inspection

### 46.1. Installed Scanner Version

The local Trivy installation was inspected using:

```bash
trivy --version
```

The observed local scanner version was:

```text
Version: 0.76.2
```

The output also displayed vulnerability database metadata.

The observed database information included:

```text
Database version: 2
UpdatedAt: 2026-12-02T07:04:53Z
DownloadedAt: 2026-12-02T08:24:15Z
```

The database metadata was associated with the previous
local Docker security exercises.

### 46.2. Scanner Version Versus Database Version

The Trivy executable version identifies the scanner
software implementation.

The vulnerability database version and update timestamps
describe the vulnerability information available to
that scanner.

These are separate components.

Updating the scanner executable does not necessarily
mean that its vulnerability database is current.

Updating the vulnerability database does not necessarily
update the scanner executable.

Both components influence the scanning process.

### 46.3. Local Scanner Versus CI Scanner

The locally installed Trivy executable was not directly
used by the GitHub-hosted CI runner.

The GitHub Actions workflow installed and executed
its own scanner.

The local workstation and GitHub-hosted runner had
independent software installations.

The local scanner remained at version 0.76.2.

The CI scanner was subsequently configured to use
version 0.77.0.

Updating the CI scanner configuration did not modify
the local Trivy installation.

## 47. Trivy GitHub Actions Integration

### 47.1. GitHub Action Selection

The selected GitHub Action was:

```yaml
uses: aquasecurity/trivy-action@v0.36.0
```

This action integrates Trivy execution into
GitHub Actions workflows.

The action handles operations such as:

- Scanner installation.
- Scanner configuration.
- Vulnerability database preparation.
- Image scanning.
- Result formatting.
- Exit status propagation.

The GitHub Action version and the Trivy executable
version are separate version identifiers.

### 47.2. Initial Security Gate Configuration

The initial security gate configuration was
equivalent to:

```yaml
- name: Scan production image with Trivy
  uses: aquasecurity/trivy-action@v0.36.0
  with:
    scan-type: 'image'
    image-ref: 'devops-go:ci'
    scanners: 'vuln'
    format: 'table'
    severity: 'HIGH,CRITICAL'
    vuln-type: 'os,library'
    ignore-unfixed: false
    exit-code: '1'
  env:
    TRIVY_IMAGE_SRC: docker
```

This listing describes the initial scanning policy.

An explicit scanner executable version was introduced
later in the lesson.

### 47.3. Scan Type

```yaml
scan-type: 'image'
```

This instructs Trivy to scan a container image.

The scan target is the production Docker image
created during the preceding CI build step.

The scanner is not merely inspecting the Dockerfile
as a text document.

It inspects supported content within the built image.

### 47.4. Image Reference

```yaml
image-ref: 'devops-go:ci'
```

This selects the temporary CI image.

The image was already built and validated by the
previous CI steps.

The scanner does not need to rebuild the application.

It scans the locally available image associated
with this reference.

### 47.5. Scanner Selection

```yaml
scanners: 'vuln'
```

This selects vulnerability scanning.

The configuration does not request every available
Trivy security scanner.

For example, the implemented policy did not include
a dedicated secret scanning or configuration
misconfiguration scanning stage.

A successful vulnerability scan must therefore be
interpreted within the configured scanner scope.

### 47.6. Report Format

```yaml
format: 'table'
```

This configures human-readable table output.

The results become visible in the GitHub Actions logs.

A table is convenient for interactive investigation.

Other formats can support automated report processing,
security dashboards and long-term vulnerability tracking.

The lesson did not introduce a separate persistent
SARIF or JSON vulnerability report artifact.

### 47.7. Severity Filtering

```yaml
severity: 'HIGH,CRITICAL'
```

The scanner reports vulnerabilities matching the
selected severity categories.

The CI security policy therefore focuses on HIGH
and CRITICAL findings.

LOW, MEDIUM and UNKNOWN severity findings are not
included in this configured reporting and failure policy.

Consequently, a successful scan does not establish
that the image contains zero vulnerabilities across
all severity categories.

### 47.8. Vulnerability Types

```yaml
vuln-type: 'os,library'
```

This includes operating system and supported
application library vulnerabilities.

Operating system scanning identifies issues associated
with packages installed in the Alpine runtime image.

Application library scanning can identify vulnerabilities
associated with application dependencies and supported
compiled binary metadata.

Both categories were important for this Go application.

### 47.9. Unfixed Vulnerabilities

```yaml
ignore-unfixed: false
```

This configuration does not exclude vulnerabilities
merely because a fixed package version is unavailable.

A HIGH or CRITICAL vulnerability can therefore cause
the security gate to fail even when no immediate
software upgrade is available.

The selected policy is stricter than a policy that
only blocks vulnerabilities with available fixes.

A production organization may require a documented
exception process for vulnerabilities that cannot
immediately be remediated.

No such exception was introduced during this lab.

### 47.10. Security Gate Exit Code

```yaml
exit-code: '1'
```

This configures Trivy to return exit status 1 when
matching vulnerability findings are present.

GitHub Actions interprets the non-zero exit status
as an unsuccessful step.

The subsequent ordinary CI steps do not execute.

The workflow did not configure continue-on-error
for the vulnerability scanning step.

The scanner was therefore a mandatory security gate.

Scanner execution errors can also cause the step to fail.

An unsuccessful scan must be investigated to distinguish
a policy violation from an operational scanner failure.

### 47.11. Docker Image Source

```yaml
env:
  TRIVY_IMAGE_SRC: docker
```

This directs Trivy to use the Docker image source.

The intended scan target is the image already
available through the runner's Docker engine.

This makes the image source explicit and avoids
unnecessary ambiguity with other supported image sources.

### 47.12. Security Gate Commit

The initial security scanning step was introduced in:

```text
7e3f2b1
```

The workflow was committed and pushed to the main branch.

The following CI execution performed the first
automated vulnerability scan of the production image.

## 48. First Automated Vulnerability Scan

### 48.1. Scanner Installation

The first automated scan used:

```text
Trivy GitHub Action: v0.36.0
Trivy executable: v0.70.0
```

The executable version was selected through the
action's default scanner version configuration.

An explicit executable version had not yet been
specified in the workflow.

### 48.2. Scanner Binary Cache

The first scanner installation encountered a
cache miss for:

```text
trivy-binary-v0.70.0-Linux-X64
```

The scanner executable therefore needed to be installed.

The resulting scanner binary cache contained
approximately:

```text
43,744,453 bytes
```

Caching the scanner executable can reduce repeated
installation overhead in subsequent workflow executions.

The cache is an execution optimization.

It is not a replacement for selecting an appropriate
scanner version.

### 48.3. Vulnerability Database Download

The first scan also encountered a vulnerability
database cache miss.

The vulnerability database was retrieved from:

```text
mirror.gcr.io/aquasec/trivy-db:2
```

The reported download size was approximately:

```text
148.81 MiB
```

The database download occurred on December 17, 2026.

The observed download interval was approximately:

```text
12:27:49Z - 12:27:54Z
```

The scanner required the vulnerability information
before completing the image analysis.

### 48.4. Operating System Detection

Trivy identified the runtime operating system as:

```text
Alpine Linux 3.24.4
```

The scanner identified 16 operating system packages.

This was consistent with the small Alpine runtime
environment created by the production Dockerfile.

### 48.5. Compiled Application Detection

Trivy also identified a Go application binary.

The detected application target was:

```text
app/server
```

The scanner was able to inspect supported Go binary
metadata and identify relevant compiled components.

This demonstrated that vulnerability scanning was
not limited to the Alpine package inventory.

### 48.6. First Scan Results

The first automated scan produced the following
reported results under the configured policy:

| Scan target | HIGH | CRITICAL |
|---|---:|---:|
| Alpine operating system packages | 0 | 0 |
| Compiled Go application | 6 | 0 |
| Total | 6 | 0 |

The operating system package scan passed the
configured severity policy.

The compiled Go application did not pass.

The vulnerabilities were associated with the
Go standard library version embedded in the binary.

The affected version reported by the scanner was:

```text
stdlib 1.27.4
```

### 48.7. Reported Vulnerability Identifiers

The historical scan output identified the following
six HIGH severity findings:

```text
CVE-2026-97044
CVE-2026-97047
CVE-2026-97048
CVE-2026-97049
CVE-2026-97050
CVE-2026-97053
```

The scanner reported Go 1.27.5 as a fixed version
for these findings.

Some findings also listed fixes in another Go
release series.

The selected remediation was to upgrade the
existing Go 1.27 release series to version 1.27.5.

These identifiers and classifications document the
historical scanner output from this lab.

They are not presented as an independently updated
vulnerability database assessment.

### 48.8. Scan Warnings

The initial scan displayed an operating system
end-of-life information warning.

A warning concerning the scanner's operating system
support information does not independently establish
that the detected operating system is actually
end of life.

The scanner also displayed information concerning
vendor-provided vulnerability severity classifications.

These messages were distinguished from the six
reported HIGH severity findings.

The actual policy violation was established by
the vulnerability findings and the scanner exit status.

### 48.9. Security Gate Failure

The first vulnerability scan returned:

```text
Exit status: 1
```

The reported scan duration was approximately:

```text
7878 milliseconds
```

GitHub Actions marked the security scanning step
as unsuccessful.

This was an actual vulnerability-related security
gate failure.

It was not an intentionally simulated vulnerability
or a manually forced scanner failure.

### 48.10. Historical Implementation Boundary

At the time of the first vulnerability scanning
failure, the complete image publishing job had
not yet been implemented.

The failed scan demonstrated that the configured
security gate rejected the image.

It did not independently demonstrate that an
already implemented ACR publishing job had been
prevented from running.

The delivery job dependency was introduced and
validated in subsequent implementation stages.

## 49. Vulnerability Root Cause Analysis

### 49.1. Initial Observation

The Alpine runtime package scan reported zero
HIGH and CRITICAL findings.

The compiled Go application scan reported six
HIGH findings.

This established that the relevant vulnerability
source was different from the installed Alpine
package inventory.

### 49.2. Compiled Go Standard Library

The Go application was compiled using the
Go builder image.

The production Dockerfile initially used:

```dockerfile
FROM golang:1.27.4-alpine AS builder
```

The Go compiler produced the application executable.

Relevant Go standard library code was incorporated
into the compiled application binary.

The binary was subsequently copied into the
Alpine runtime stage.

### 49.3. Multi-Stage Build Security Implications

```text
Go builder image
    |
    | Go compiler and standard library
    v
Compiled application binary
    |
    | COPY --from=builder
    v
Alpine runtime image
```

The final image did not contain the complete
Go development toolchain.

However, the compiled application could still
contain vulnerable Go standard library code.

Removing the compiler from the final image does
not automatically remove vulnerabilities embedded
in the compiled application.

### 49.4. Why Alpine Package Updates Were Insufficient

The runtime Dockerfile already executed:

```dockerfile
RUN apk upgrade --no-cache
```

This updates installed Alpine packages.

It does not rebuild the Go application using a
different Go compiler version.

The vulnerable Go standard library code was
associated with the compiled application binary.

The remediation therefore needed to occur in
the builder stage.

### 49.5. Selected Remediation Strategy

The selected strategy was:

1. Verify the availability of the patched Go image.
2. Update the production Dockerfile builder version.
3. Update the CI unit testing toolchain version.
4. Commit the changes.
5. Execute the complete CI pipeline again.
6. Verify that the vulnerability findings are resolved.

The vulnerability severity policy was not weakened.

The scanner exit code remained unchanged.

The findings were not hidden using an ignore file.

The application was rebuilt using the patched
Go toolchain.

## 50. Go Toolchain Security Remediation

### 50.1. Patched Image Availability

The patched Go image was inspected using:

```bash
docker manifest inspect golang:1.27.5-alpine
```

Command explanation:

- docker manifest inspect retrieves manifest information
  for the selected image reference.
- golang identifies the image repository.
- 1.27.5-alpine identifies the selected image tag.

The command was used to verify that the intended
patched image was available.

It did not execute a container.

### 50.2. Multi-Platform Image Manifest

The returned metadata described an OCI image index.

The index contained entries for several Linux
CPU architectures.

Observed platforms included:

```text
linux/amd64
linux/arm/v6
linux/arm/v7
linux/arm64/v8
linux/386
linux/ppc64le
linux/riscv64
linux/s390x
```

The output also contained entries with unknown
operating system and architecture values.

Such entries may represent additional artifact
metadata, including attestations.

Their exact content was not separately inspected.

They were therefore not treated as ordinary
runnable Linux platform images.

### 50.3. AMD64 Manifest Digest

The observed AMD64 manifest digest was:

```text
sha256:bb0124fdd77229d64a02467c0767f5b4f5909e3a16698c50044e5c9c972eddc5
```

This identified the platform-specific manifest
reported during the inspection.

It was not inserted into the Dockerfile.

The implementation continued to use the
versioned Go image tag.

### 50.4. Existing Go Version References

The relevant version references were located using:

```bash
grep -n 'golang:' \
  docker/multistage-lab/Dockerfile.production \
  .github/workflows/docker-ci-cd.yml
```

Command explanation:

- grep searches files for matching text.
- -n includes matching line numbers.
- golang: identifies the Go image references.
- The two file arguments restrict the search to
  the relevant production build and CI workflow.

The existing Go version appeared in both files.

Updating both references maintained consistency
between the testing and production build toolchains.

### 50.5. Version Replacement

The Go version was updated using:

```bash
sed -i \
  's/golang:1\.27\.4-alpine/golang:1.27.5-alpine/g' \
  docker/multistage-lab/Dockerfile.production \
  .github/workflows/docker-ci-cd.yml
```

Command explanation:

- sed performs text substitution.
- -i modifies the selected files in place.
- s defines the substitution operation.
- Escaped dots in the search expression match
  literal version separator characters.
- g replaces all matching occurrences on each line.
- The final two arguments identify the target files.

The previous Go image reference was:

```text
golang:1.27.4-alpine
```

The replacement was:

```text
golang:1.27.5-alpine
```

Only the production Dockerfile and the active
Docker CI/CD workflow were modified.

The older Dockerfile variants from previous
lessons were preserved.

### 50.6. Change Verification

The changes were inspected using:

```bash
git --no-pager diff -- \
  docker/multistage-lab/Dockerfile.production \
  .github/workflows/docker-ci-cd.yml

git diff --check

git diff --stat
```

The observed change summary contained:

```text
2 insertions
2 deletions
```

The two version references were replaced.

No security gate policy changes were introduced.

### 50.7. Remediation Commit

The remediation was committed in:

```text
d8ebdfd
```

The commit updated the Go toolchain references
to the patched version.

The changes were pushed to the main branch.

This triggered a new CI execution.

## 51. Security Validation After Remediation

### 51.1. New CI Execution

The updated workflow repeated the CI stages.

The application unit tests were executed using
Go 1.27.5.

The production image was rebuilt using the
updated builder image.

The resulting application binary was therefore
compiled using the patched Go toolchain.

The new image was inspected, started and
scanned again.

### 51.2. Scanner Binary Cache Hit

The second vulnerability scan still used
Trivy executable version 0.70.0.

The previously created scanner binary cache
was available.

The scanner installation benefited from a
cache hit.

This reduced the need to repeat the complete
scanner installation process.

### 51.3. Vulnerability Database Retrieval

The second scan encountered another vulnerability
database cache miss.

The database was downloaded again.

The reported download size was approximately:

```text
148.81 MiB
```

The observed download interval was:

```text
2026-12-17 12:38:46Z - 12:38:51Z
```

This demonstrated that a scanner binary cache
hit does not necessarily imply a vulnerability
database cache hit.

### 51.4. Successful Remediation Results

The second scan reported:

| Scan target | HIGH | CRITICAL |
|---|---:|---:|
| Alpine operating system packages | 0 | 0 |
| Compiled Go application | 0 | 0 |
| Total | 0 | 0 |

All six previously reported HIGH severity
findings were absent from the new scan results.

The configured security gate completed successfully.

The reported scan duration was approximately:

```text
5761 milliseconds
```

### 51.5. Before and After Comparison

| Property | Before remediation | After remediation |
|---|---|---|
| Go builder version | 1.27.4 | 1.27.5 |
| CI testing toolchain | 1.27.4 | 1.27.5 |
| Trivy executable | 0.70.0 | 0.70.0 |
| HIGH findings | 6 | 0 |
| CRITICAL findings | 0 | 0 |
| Security policy | HIGH,CRITICAL | HIGH,CRITICAL |
| Security gate | Failed | Passed |

The observed improvement was achieved without
weakening the configured vulnerability policy.

The remediation changed the affected software
version rather than suppressing the findings.

### 51.6. Security Validation Interpretation

The successful scan established that the rebuilt
image satisfied the configured vulnerability
policy at the time of scanning.

It did not establish that:

- The image contained no LOW or MEDIUM findings.
- The image contained no unknown vulnerabilities.
- Every application dependency was exhaustively analyzed.
- Future vulnerability database updates would report
  the same result.
- The image was secure against every possible attack.

The result must be interpreted within the scanner,
database, image and policy context.

## 52. Trivy Scanner Version Management

### 52.1. Action Version Versus Scanner Version

The workflow referenced:

```yaml
uses: aquasecurity/trivy-action@v0.36.0
```

However, the execution logs showed:

```text
Trivy version: 0.70.0
```

The GitHub Action version did not directly
correspond to the Trivy executable version.

The action defined its own default scanner
version.

### 52.2. Action Configuration Inspection

The action's published configuration was inspected.

```bash
curl -fsSL \
  https://raw.githubusercontent.com/aquasecurity/trivy-action/v0.36.0/action.yaml \
  | grep -A 6 -E '^  version:'
```

Command explanation:

- curl retrieves content from the supplied URL.
- -f returns a failure for applicable HTTP errors.
- -s suppresses ordinary progress output.
- -S displays errors despite silent mode.
- -L follows HTTP redirects.
- The pipe passes the downloaded text to grep.
- grep -A 6 displays the matching line and six
  subsequent lines.
- -E enables extended regular expressions.
- The search expression selects the version input
  declaration in the action configuration.

The inspection established that the selected
action defaulted to Trivy version 0.70.0.

### 52.3. Explicit Scanner Version Selection

The workflow was updated to explicitly select:

```yaml
version: 'v0.77.0'
```

This made the scanner executable version
visible in the workflow configuration.

The selected version was newer than the
previous default version.

The action itself remained at version 0.36.0.

### 52.4. Scanner Version Insertion

The version input was inserted using:

```bash
sed -i \
  "/^          scan-type: 'image'$/i\          version: 'v0.77.0'" \
  .github/workflows/docker-ci-cd.yml
```

Command explanation:

- sed modifies the workflow file.
- -i applies the modification in place.
- The search expression identifies the existing
  scan-type input line.
- The caret anchors the match to the beginning
  of the line.
- The dollar sign anchors the match to the end
  of the line.
- The i operation inserts a new line before
  the matching line.

The indentation was selected to match the
existing YAML with-input configuration.

YAML indentation determines the structure
of the configuration.

Incorrect indentation can produce an invalid
workflow or change its interpretation.

### 52.5. Final Security Gate Configuration

The final scanning configuration was equivalent to:

```yaml
- name: Scan production image with Trivy
  uses: aquasecurity/trivy-action@v0.36.0
  with:
    version: 'v0.77.0'
    scan-type: 'image'
    image-ref: 'devops-go:ci'
    scanners: 'vuln'
    format: 'table'
    severity: 'HIGH,CRITICAL'
    vuln-type: 'os,library'
    ignore-unfixed: false
    exit-code: '1'
  env:
    TRIVY_IMAGE_SRC: docker
```

The security policy remained unchanged.

Only the explicit scanner executable version
was added.

### 52.6. Scanner Version Commit

The scanner version change was committed as:

```text
43080f4 ci(docker): pin Trivy scanner version to v0.77.0
```

The workflow was pushed to the main branch.

A new CI execution was triggered.

### 52.7. Execution Log Correlation

When investigating a configuration change, the
execution logs must correspond to the correct
workflow run and Git commit.

An earlier scan log was initially inspected
again during the scanner version verification.

That earlier log still reported version 0.70.0.

The correct workflow run associated with
commit 43080f4 was subsequently inspected.

It confirmed that the explicit scanner
version configuration was working.

No scanner cache deletion was required.

The relevant workflow execution was:

```text
Run number: 7
Commit: 43080f4
```

The historical job URL was:

```text
https://github.com/Tomislav89/azure-learning-labs/actions/runs/50055410358/job/154312246257
```

### 52.8. Scanner Installation Verification

The correct workflow logs confirmed:

```text
Trivy version: 0.77.0
```

The setup process used the setup-trivy action.

The observed setup action commit was:

```text
3fb12ec12f41e471780db15c232d5dd185dcb514
```

The observed Trivy source revision was:

```text
75c4dc0f45c5d7ffd05ae26df1e0c666787bdf2a
```

The scanner executable was installed under:

```text
/home/runner/.local/bin/trivy-bin/trivy
```

The installation directory was added to the
runner's executable search path.

### 52.9. PATH Environment Variable

PATH is an environment variable containing
directories searched when executing commands.

When a directory is added to PATH, an executable
within that directory can be invoked using its
command name rather than its complete path.

The scanner setup process made the installed
Trivy executable available to subsequent
workflow operations.

### 52.10. Version-Specific Binary Cache

The updated scanner used the cache key:

```text
trivy-binary-v0.77.0-Linux-X64
```

The previous scanner used:

```text
trivy-binary-v0.70.0-Linux-X64
```

The version difference resulted in a different
scanner binary cache key.

The new scanner installation encountered a
cache miss.

The new binary cache was subsequently saved.

Its reported size was:

```text
48,579,910 bytes
```

The observed setup duration was approximately:

```text
4500 milliseconds
```

### 52.11. Vulnerability Database Cache Hit

The same workflow execution restored the
vulnerability database cache.

The observed cache key was:

```text
cache-trivy-2026-12-17
```

The reported cache size was:

```text
110,725,774 bytes
```

The database cache restoration took approximately:

```text
4661 milliseconds
```

A complete vulnerability database download
was not required during this scan.

The scanner executable cache and vulnerability
database cache were therefore demonstrated
as separate caching mechanisms.

## 53. Final Trivy Security Validation

### 53.1. Final Scanner Results

The explicitly selected Trivy 0.77.0 scanner
analyzed the production image.

The observed scan targets remained:

- Alpine Linux 3.24.4.
- 16 operating system packages.
- One detected Go application binary.
- Application target app/server.

The reported results were:

| Scan target | HIGH | CRITICAL |
|---|---:|---:|
| Alpine operating system packages | 0 | 0 |
| Compiled Go application | 0 | 0 |

The security gate completed successfully.

### 53.2. Observed Scan Timing

The recorded scan durations were:

| Execution | Scanner version | Scan duration |
|---|---|---:|
| Initial failed scan | 0.70.0 | 7878 ms |
| Successful remediated scan | 0.70.0 | 5761 ms |
| Explicitly versioned scan | 0.77.0 | 436 ms |

The final observed scan operation was approximately
94.5 percent shorter than the first scan operation.

The calculation is:

```text
(7878 - 436) / 7878 * 100
```

This comparison describes the recorded scan
operation durations.

It is not a controlled scanner performance benchmark.

The final execution benefited from a restored
vulnerability database cache.

The executions also differed in scanner version,
image content and initialization conditions.

The shorter duration cannot therefore be attributed
exclusively to the newer scanner executable.

### 53.3. Complete Workflow Duration

The successful scanner version validation run
completed in approximately:

```text
56 seconds
```

The complete workflow duration included other
operations beyond vulnerability scanning.

Examples include:

- Runner initialization.
- Repository checkout.
- Go toolchain preparation.
- Application unit testing.
- Production image building.
- Image inspection.
- Container smoke testing.
- Scanner setup.
- Cache restoration.
- Post-step cleanup.

The vulnerability scan duration must not be
confused with the complete workflow duration.

### 53.4. Version Pinning Limitations

The explicit version input improved control
over the selected Trivy executable version.

However, the GitHub Action was still referenced
using a version tag.

The scanner version was also selected through
a release version identifier rather than an
independently verified immutable binary digest.

The vulnerability database remained dynamic.

The configuration was therefore more explicit,
but it was not a fully immutable security
scanning environment.

A production implementation could additionally
consider immutable action commit references and
verified scanner release artifacts.

## 54. Security Remediation Workflow

### 54.1. Implemented Remediation Process

The lesson demonstrated the following security
remediation process:

```mermaid
flowchart TD
    A[Build application image] --> B[Scan image]
    B --> C[Six HIGH findings]
    C --> D[Identify affected Go standard library]
    D --> E[Inspect patched Go image]
    E --> F[Update builder and test toolchain]
    F --> G[Commit and push]
    G --> H[Repeat complete CI pipeline]
    H --> I[Zero HIGH and CRITICAL findings]
    I --> J[Security gate passes]
```

The important outcome was not merely obtaining
a successful scanner result.

The lesson demonstrated how to investigate the
affected component and remediate the actual
software version.

### 54.2. Remediation Versus Suppression

Remediation changes the affected software or
configuration to address the vulnerability.

Suppression changes how a finding is reported
or evaluated by the security policy.

Examples of suppression may include:

- Excluding a vulnerability identifier.
- Ignoring unfixed vulnerabilities.
- Reducing the selected severity categories.
- Allowing the security step to fail without
  failing the workflow.

Suppression can be appropriate in a controlled
risk exception process.

However, it does not independently remove
the underlying vulnerability.

No vulnerability suppression was introduced
during this lesson.

### 54.3. Continuous Security Validation

A successful vulnerability scan is a
point-in-time assessment.

New vulnerabilities can be disclosed after
an image has been built and published.

A previously successful image can therefore
require remediation later.

Production security processes may include:

- Scheduled image rescanning.
- Dependency update automation.
- Base image update automation.
- Vulnerability exception tracking.
- Registry-side security monitoring.
- Image signing and provenance.
- Software Bill of Materials generation.

These additional security lifecycle mechanisms
were not implemented in this lesson.

## 55. Docker Image Versioning

### 55.1. Versioning Objective

After successful application and security
validation, the production image required
a meaningful version identifier.

The temporary CI image used:

```text
devops-go:ci
```

This tag identifies the image within the
current CI execution environment.

It does not uniquely identify the source
code revision associated with the image.

A Git commit SHA was selected as the
published image version.

### 55.2. Git Commit Identity

A Git commit identifies a specific version
of repository history.

A commit contains information associated with:

- Repository tree content.
- Parent commit references.
- Author information.
- Committer information.
- Commit message.

The commit identifier is derived from the
commit object.

A Git commit SHA identifies the source
revision used by the pipeline.

It is not a digest of the resulting Docker image.

### 55.3. Full Commit SHA Inspection

The current commit identifier was inspected.

```bash
git rev-parse HEAD
```

Command explanation:

- git rev-parse resolves Git revision references.
- HEAD identifies the current checked-out commit.

The observed full commit SHA during the
local versioning exercise was:

```text
43080f4dabbc1e24ab44e89a31cd01122d372ab1
```

### 55.4. Short Commit SHA Inspection

The abbreviated commit identifier was inspected.

```bash
git rev-parse --short HEAD
```

Observed result:

```text
43080f4
```

The short SHA is useful for human-readable
commit history.

The complete SHA provides a more explicit
source revision identifier.

The pipeline selected the complete SHA for
the published image tag.

### 55.5. Repository Baseline Inspection

The versioning exercise also inspected:

```bash
git status

git log -5 --oneline
```

The repository was on the main branch.

The working tree was clean.

This established the local source revision
context before constructing the image reference.

## 56. Git SHA Image Reference Construction

### 56.1. Git SHA Variable

The local Git commit SHA was captured using:

```bash
GIT_SHA=$(git rev-parse HEAD)
```

The command substitution executes git rev-parse.

The returned commit identifier is assigned
to the GIT_SHA shell variable.

### 56.2. Image Repository Variable

```bash
IMAGE_NAME="devops-go"
```

This identifies the Docker image repository.

It does not contain the registry hostname
or version tag.

### 56.3. Image Tag Variable

```bash
IMAGE_TAG="$GIT_SHA"
```

The IMAGE_TAG variable receives the complete
Git commit identifier.

The tag therefore associates the image
reference with a source revision.

### 56.4. Registry Login Server Variable

```bash
ACR_LOGIN_SERVER="acrdockercicdlab2026.azurecr.io"
```

This identifies the destination registry
login server.

The registry hostname is part of the
fully qualified Docker image reference.

### 56.5. Complete Image Reference

```bash
FULL_IMAGE_NAME="${ACR_LOGIN_SERVER}/${IMAGE_NAME}:${IMAGE_TAG}"
```

The resulting reference combines:

```text
Registry login server
    +
Repository name
    +
Version tag
```

The braces delimit Bash variable names.

The slash separates the registry hostname
from the repository name.

The colon separates the repository name
from the tag.

### 56.6. Variable Inspection

The constructed values were inspected.

```bash
echo "$GIT_SHA"

echo "$IMAGE_NAME"

echo "$IMAGE_TAG"

echo "$ACR_LOGIN_SERVER"

echo "$FULL_IMAGE_NAME"
```

The resulting fully qualified image reference was:

```text
acrdockercicdlab2026.azurecr.io/devops-go:43080f4dabbc1e24ab44e89a31cd01122d372ab1
```

The local exercise constructed and inspected
the image reference.

It did not tag the old local production
image with the new Git commit SHA.

### 56.7. Source Revision Accuracy

The locally available production image had
been built during an earlier Docker lesson.

Assigning the current Git commit SHA to
that older image could incorrectly imply
that it had been built from the current
source revision.

The versioning exercise therefore avoided
relabeling the old local image.

The actual SHA-based image tag was assigned
inside the CI pipeline to the newly built
and validated image.

## 57. GitHub Actions Execution Variables

### 57.1. GITHUB_SHA

GitHub Actions provides the GITHUB_SHA
environment variable.

It identifies the commit associated with
the workflow event.

The CI workflow used:

```bash
IMAGE_TAG="$GITHUB_SHA"
```

For the eligible main branch push event,
this value identified the pushed source
revision used by the workflow.

For pull request events, GITHUB_SHA may
identify a generated pull request merge
commit rather than the contributor's
original branch head commit.

This distinction is important when
designing artifact versioning strategies.

### 57.2. GITHUB_REF

GITHUB_REF identifies the relevant Git
reference associated with the event.

For a push to main, the expected value is:

```text
refs/heads/main
```

A pull request workflow can have a
different reference format.

The workflow used the GitHub expression
context to determine delivery eligibility.

### 57.3. GITHUB_REF_NAME

GITHUB_REF_NAME provides the shorter
reference name associated with the event.

For a main branch push, this is normally:

```text
main
```

The exact value depends on the event type.

### 57.4. GITHUB_REPOSITORY

GITHUB_REPOSITORY identifies the repository
associated with the workflow execution.

For this lab, the repository was:

```text
Tomislav89/azure-learning-labs
```

### 57.5. GITHUB_RUN_ID

GITHUB_RUN_ID identifies a workflow run.

It is useful for correlating logs, artifacts
and workflow execution metadata.

A rerun of an existing workflow run does not
necessarily receive a different run ID.

The run attempt is a separate execution
property.

### 57.6. GITHUB_RUN_NUMBER

GITHUB_RUN_NUMBER identifies the sequential
run number associated with a particular
workflow.

It is useful for human-readable workflow
execution tracking.

It is not a source code commit identifier.

### 57.7. GITHUB_WORKSPACE

GITHUB_WORKSPACE identifies the repository
workspace on the runner.

It was previously used to construct the
application source bind mount for Go tests.

### 57.8. GITHUB_EVENT_NAME

GITHUB_EVENT_NAME identifies the event
that triggered the workflow.

Relevant values include:

```text
push
pull_request
workflow_dispatch
```

The equivalent GitHub Actions expression
context was used to restrict delivery
to eligible main branch push events.

### 57.9. Variable Summary

| Variable | Purpose |
|---|---|
| GITHUB_SHA | Source revision associated with the event |
| GITHUB_REF | Full Git reference |
| GITHUB_REF_NAME | Short reference name |
| GITHUB_REPOSITORY | Repository identity |
| GITHUB_RUN_ID | Workflow run identity |
| GITHUB_RUN_NUMBER | Sequential workflow run number |
| GITHUB_WORKSPACE | Runner repository workspace |
| GITHUB_EVENT_NAME | Triggering event type |

The variables are provided by GitHub Actions.

They do not require manual configuration
as repository variables.

## 58. Automated Docker Image Versioning

### 58.1. Versioning Step

The CI pipeline introduced a dedicated
image versioning step after the Trivy scan.

The implemented logic was equivalent to:

```bash
IMAGE_NAME="devops-go"
IMAGE_TAG="$GITHUB_SHA"
ACR_LOGIN_SERVER="acrdockercicdlab2026.azurecr.io"

FULL_IMAGE_NAME="${ACR_LOGIN_SERVER}/${IMAGE_NAME}:${IMAGE_TAG}"

echo "Git SHA: $GITHUB_SHA"
echo "Source image: ${IMAGE_NAME}:ci"
echo "Versioned image: $FULL_IMAGE_NAME"

docker tag "${IMAGE_NAME}:ci" "$FULL_IMAGE_NAME"

docker image ls "$ACR_LOGIN_SERVER/$IMAGE_NAME"

SOURCE_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "${IMAGE_NAME}:ci")

VERSIONED_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "$FULL_IMAGE_NAME")

echo "Source image ID: $SOURCE_IMAGE_ID"
echo "Versioned image ID: $VERSIONED_IMAGE_ID"

if [ "$SOURCE_IMAGE_ID" != "$VERSIONED_IMAGE_ID" ]; then
  echo "Image identity validation failed"
  exit 1
fi

echo "Image identity validation passed"
```

This listing documents the implemented versioning
behavior.

Exact variable names and output messages should
be checked against the committed workflow file.

### 58.2. Docker Tag Operation

```bash
docker tag "${IMAGE_NAME}:ci" "$FULL_IMAGE_NAME"
```

The docker tag command creates another reference
to an existing Docker image.

The first argument identifies the source image.

The second argument defines the new image reference.

The operation does not rebuild the application.

It does not create an independent copy of every
image filesystem layer.

It associates another name and tag with the
existing image content.

### 58.3. Registry Authentication Is Not Required for Tagging

The target image reference contains an Azure
Container Registry hostname.

However, the docker tag operation is local
to the runner's Docker engine.

It does not communicate with the remote
registry merely because the reference
contains a registry hostname.

Azure authentication is therefore not
required during this versioning operation.

Authentication is required later when
the image is actually pushed to ACR.

### 58.4. Source and Versioned Image References

Conceptually:

```text
devops-go:ci
       |
       v
Docker image content
       ^
       |
acrdockercicdlab2026.azurecr.io/devops-go:<git-sha>
```

Both references identify the same locally
available image after successful tagging.

This relationship was validated using
Docker image identifiers.

### 58.5. Image Identity Validation

The original image identifier was retrieved.

```bash
SOURCE_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "${IMAGE_NAME}:ci")
```

The versioned image identifier was retrieved.

```bash
VERSIONED_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "$FULL_IMAGE_NAME")
```

The two values were compared.

```bash
if [ "$SOURCE_IMAGE_ID" != "$VERSIONED_IMAGE_ID" ]; then
  echo "Image identity validation failed"
  exit 1
fi
```

The != operator performs a string inequality
comparison in this shell conditional.

A mismatch causes the versioning step
to fail.

A successful comparison establishes that
the two references identify the same
local image configuration.

### 58.6. Versioning Commit

The versioning step was introduced in:

```text
3083b44 ci(docker): implement Git SHA image versioning
```

The workflow modification added 33 lines.

The commit was pushed to the main branch.

The subsequent CI execution validated the
versioning operation.

## 59. Observed Automated Versioning Results

### 59.1. Source Revision

The successful versioning execution used:

```text
3083b4428a63f1e9627089bd4aab3fa9bdbff27b
```

This was the full Git SHA associated with
the workflow execution.

### 59.2. Source Image Reference

```text
devops-go:ci
```

This was the newly built and validated
production image.

### 59.3. Versioned Image Reference

```text
acrdockercicdlab2026.azurecr.io/devops-go:3083b4428a63f1e9627089bd4aab3fa9bdbff27b
```

The image reference included the complete
source revision identifier.

### 59.4. Image Identity Comparison

Both references reported the same image ID:

```text
sha256:d468e23aac13aa9dfcc93b7e0fe97bc98d5098678de288d8c887a4690cb6ce62
```

The identity comparison passed.

The versioned image was therefore associated
with the same image configuration as the
previously validated CI image.

### 59.5. Reported Image Size

The Docker image listing reported approximately:

```text
Disk usage: 37.4 MB
Content size: 12 MB
```

These values describe different Docker
storage metrics.

The image tagging operation did not
require rebuilding the application.

The listing did not establish that each
tag consumed an independent complete
copy of the image storage.

### 59.6. Versioning Execution Boundary

At this implementation stage, the
versioned image remained in the CI
runner's Docker engine.

It was not yet published to Azure
Container Registry.

The successful tagging operation was
not treated as proof of registry
publishing.

The subsequent artifact transfer and
delivery stages implemented that capability.

## 60. Docker Tags, Image IDs and Digests

### 60.1. Docker Tag

A Docker tag is a human-readable reference
associated with an image.

Examples:

```text
devops-go:ci
devops-go:production
devops-go:1.0.0
devops-go:3083b4428a63f1e9627089bd4aab3fa9bdbff27b
```

Tags can communicate version information,
environment information or another naming
convention.

A tag is not inherently immutable.

An authorized registry operation may
associate the same tag with different
image content.

### 60.2. Git SHA Tag

A Git SHA-based tag provides a relationship
between the image reference and the
source code revision.

Benefits include:

- Source revision traceability.
- Easier correlation with CI logs.
- Explicit version identification.
- Reduced reliance on ambiguous latest tags.
- Improved rollback selection when previous
  versions remain available.

However, the Git SHA tag is still a Docker
tag.

The registry must enforce additional controls
if tag immutability is required.

### 60.3. Docker Image ID

The Docker image ID identifies the local
image configuration.

It is commonly represented as a SHA256
digest.

Example:

```text
sha256:d468e23aac13aa9dfcc93b7e0fe97bc98d5098678de288d8c887a4690cb6ce62
```

The image configuration contains metadata
associated with the image.

Its content includes references to the
image filesystem layer identities.

The image ID is not a Git commit SHA.

### 60.4. Registry Manifest Digest

A registry manifest digest identifies the
content of a registry manifest.

A manifest describes image components,
including references to configuration
and filesystem layer blobs.

An OCI image index can also have its own
digest and reference multiple manifests.

A registry digest-based image reference
has the following form:

```text
registry.example.com/repository@sha256:<digest>
```

The digest identifies specific registry
content rather than a mutable tag.

### 60.5. Image ID Versus Manifest Digest

The image configuration and registry
manifest are different objects.

Their digests generally identify different
content.

The local image ID must not automatically
be interpreted as the registry manifest digest.

Registry operations and Docker storage
implementations can expose different
digest-related values.

The exact object represented by a digest
must be established before comparing it
with another digest.

### 60.6. Archive Checksum

A Docker image can also be exported into
a TAR archive.

A SHA256 checksum can be calculated over
the complete archive file.

That checksum identifies the archive's
byte content.

It is not automatically equivalent to:

- The Git commit SHA.
- The Docker image ID.
- The registry manifest digest.
- The GitHub artifact ZIP digest.

Archive checksum validation was introduced
during the subsequent artifact transfer stage.

### 60.7. Identifier Comparison

| Identifier | Identifies |
|---|---|
| Git commit SHA | Source code revision |
| Docker tag | Named image reference |
| Docker image ID | Local image configuration identity |
| Registry manifest digest | Registry manifest content |
| OCI index digest | OCI index content |
| TAR SHA256 checksum | Complete TAR archive bytes |
| GitHub artifact digest | Uploaded artifact archive content |

These identifiers are related through the
delivery process but are not interchangeable.

### 60.8. Same Commit Does Not Guarantee Same Image

Building the same Git commit more than
once does not necessarily produce the
same Docker image.

Potential differences include:

- Mutable base image tags.
- Updated Alpine package repositories.
- Changed build tooling.
- Build timestamps.
- External dependency changes.

The Git commit SHA identifies the source
revision.

It does not independently guarantee
reproducible image construction.

The build-once artifact transfer strategy
addresses the risk of rebuilding between
CI and CD within one workflow execution.

### 60.9. Versioning and Rollback

A registry containing multiple versioned
images can support selection of an
earlier application version.

For example:

```text
devops-go:<previous-git-sha>
devops-go:<current-git-sha>
```

A deployment system can select the
required image version.

Digest-based deployment references can
provide stronger content identity.

The lesson published only one final
image version to the temporary registry.

A complete multi-version deployment
rollback was not implemented or tested.

## 61. Container Security and Versioning Summary

### 61.1. Completed Security Activities

- [x] Inspect local Trivy installation.
- [x] Introduce automated Trivy scanning.
- [x] Configure HIGH and CRITICAL severity filtering.
- [x] Include operating system and library vulnerabilities.
- [x] Configure mandatory security gate failure.
- [x] Observe an actual vulnerability-related CI failure.
- [x] Identify the affected Go standard library version.
- [x] Inspect the patched Go image manifest.
- [x] Update the production builder image.
- [x] Update the CI testing toolchain.
- [x] Rebuild and rescan the application image.
- [x] Verify remediation of six reported HIGH findings.
- [x] Inspect the action's default scanner version.
- [x] Configure an explicit scanner executable version.
- [x] Verify scanner installation and cache behavior.
- [x] Verify the final successful vulnerability scan.

### 61.2. Completed Versioning Activities

- [x] Inspect the current full Git commit SHA.
- [x] Inspect the abbreviated Git commit SHA.
- [x] Construct a fully qualified registry image reference.
- [x] Understand GitHub Actions execution variables.
- [x] Implement automated Git SHA-based image tagging.
- [x] Compare original and versioned image identifiers.
- [x] Verify that tagging preserves image identity.
- [x] Distinguish Git SHA, Docker tag and image digest.

### 61.3. Security and Versioning Git History

| Commit | Implementation |
|---|---|
| 7e3f2b1 | Introduce Trivy vulnerability scanning |
| d8ebdfd | Remediate the affected Go toolchain version |
| 43080f4 | Select Trivy scanner version v0.77.0 |
| 3083b44 | Implement Git SHA image versioning |

### 61.4. Final Security State

The final CI configuration used:

```text
Go toolchain: 1.27.5
Alpine runtime: 3.24.4
Trivy action: v0.36.0
Trivy scanner: v0.77.0
Severity policy: HIGH,CRITICAL
Vulnerability types: os,library
Ignore unfixed vulnerabilities: false
Security gate exit code: 1
```

The observed final vulnerability scan
reported zero HIGH and CRITICAL findings.

The result was a point-in-time assessment
under the selected scanning policy.

### 61.5. Next Implementation Stage

The production image was now:

- Successfully tested.
- Successfully built.
- Successfully inspected.
- Successfully executed.
- Successfully scanned.
- Associated with its source revision.
- Assigned a registry-qualified image reference.

The next implementation stage needed to
transfer this exact validated image from
the CI runner to the CD runner.

The delivery job would then authenticate
to Azure and publish the image without
rebuilding it.


## 44. Automated Container Security Validation

### 44.1. Security Validation Objective

The previous CI stages established that the application
could be tested, compiled, packaged and executed successfully.

However, functional correctness does not establish that
a container image is sufficiently secure.

A container image may contain vulnerabilities in:

- Operating system packages.
- Application dependencies.
- Compiled application libraries.
- Language runtime components.
- Base image components.

An application can operate correctly while containing
known security vulnerabilities.

The next implementation stage therefore introduced
automated container vulnerability scanning.

### 44.2. Security Gate

A security gate is a mandatory validation stage that
prevents an artifact from progressing when a defined
security policy is violated.

The implemented security gate was placed after the
production image build and runtime smoke test.

The resulting CI execution sequence was:

```text
Application unit tests
    |
    v
Production image build
    |
    v
Image metadata inspection
    |
    v
Container smoke test
    |
    v
Vulnerability scanning
    |
    v
Image versioning
    |
    v
Artifact generation
```

The image must satisfy the configured vulnerability
policy before it becomes eligible for delivery.

A security gate is different from an informational
security report.

An informational report may identify vulnerabilities
without preventing subsequent operations.

A mandatory security gate returns an unsuccessful
execution status when its policy is violated.

### 44.3. Security Gate Failure Propagation

```mermaid
flowchart TD
    A[Validated Docker image] --> B[Trivy vulnerability scan]
    B --> C{Security policy satisfied?}
    C -->|Yes| D[Image versioning]
    C -->|No| E[CI failure]
    D --> F[Artifact generation]
    F --> G[Continuous Delivery]
    E --> H[Investigate and remediate]
    H --> I[New Git commit]
    I --> B
```

The diagram represents the intended remediation cycle.

In the actual workflow, a new Git commit triggers
a new complete CI execution rather than only
repeating the vulnerability scan.

The application is tested and rebuilt before the
newly generated image is scanned.

## 45. Trivy Vulnerability Scanner

### 45.1. Scanner Selection

Trivy was selected as the container vulnerability scanner.

Trivy is capable of inspecting container images and
identifying known vulnerabilities in supported operating
system packages and application dependencies.

It can also perform other security scanning operations.

This lesson specifically configured vulnerability
scanning of the production Docker image.

Other Trivy scanner capabilities were outside the
implemented security policy.

### 45.2. Vulnerability Identification

A vulnerability scanner compares information extracted
from an artifact against known vulnerability information.

Relevant information may include:

- Operating system distribution.
- Operating system version.
- Installed package names.
- Installed package versions.
- Application dependency versions.
- Compiled binary metadata.

The scanner uses vulnerability databases and supported
package detection mechanisms to identify known issues.

A scanner cannot guarantee detection of every possible
security vulnerability.

Unknown vulnerabilities, unsupported package formats,
incomplete metadata and database limitations may affect
the scanning result.

### 45.3. CVE Identifiers

CVE stands for Common Vulnerabilities and Exposures.

A CVE identifier provides a standardized reference
for a publicly identified vulnerability.

An example identifier format is:

```text
CVE-YYYY-NNNNN
```

The year is part of the identifier.

It does not necessarily establish the date on which
the affected software was originally released.

The numeric identifier allows vulnerability information
to be referenced consistently across different tools,
vendors and vulnerability databases.

### 45.4. Vulnerability Severity

Vulnerability scanners commonly classify vulnerabilities
using severity categories.

| Severity | General interpretation |
|---|---|
| UNKNOWN | Severity could not be established |
| LOW | Lower assessed security impact |
| MEDIUM | Moderate assessed security impact |
| HIGH | Significant assessed security impact |
| CRITICAL | Very serious assessed security impact |

Severity classifications depend on the vulnerability
information source and its assessment methodology.

Different vulnerability databases or software vendors
may assign different severity classifications.

The implemented CI policy selected HIGH and CRITICAL
vulnerabilities.

### 45.5. Severity Versus Exploitability

A vulnerability severity classification does not
independently establish that the vulnerability is
exploitable in a particular application deployment.

Actual risk can depend on:

- Application behavior.
- Network exposure.
- Runtime privileges.
- Vulnerable code paths.
- Configuration.
- Available mitigations.
- Attacker prerequisites.

The lab intentionally used a straightforward severity-based
security policy.

A more advanced production security process could combine
severity information with application-specific risk analysis.

## 46. Local Trivy Environment Inspection

### 46.1. Installed Scanner Version

The local Trivy installation was inspected using:

```bash
trivy --version
```

The observed local scanner version was:

```text
Version: 0.76.2
```

The output also displayed vulnerability database metadata.

The observed database information included:

```text
Database version: 2
UpdatedAt: 2026-12-02T07:04:53Z
DownloadedAt: 2026-12-02T08:24:15Z
```

The database metadata was associated with the previous
local Docker security exercises.

### 46.2. Scanner Version Versus Database Version

The Trivy executable version identifies the scanner
software implementation.

The vulnerability database version and update timestamps
describe the vulnerability information available to
that scanner.

These are separate components.

Updating the scanner executable does not necessarily
mean that its vulnerability database is current.

Updating the vulnerability database does not necessarily
update the scanner executable.

Both components influence the scanning process.

### 46.3. Local Scanner Versus CI Scanner

The locally installed Trivy executable was not directly
used by the GitHub-hosted CI runner.

The GitHub Actions workflow installed and executed
its own scanner.

The local workstation and GitHub-hosted runner had
independent software installations.

The local scanner remained at version 0.76.2.

The CI scanner was subsequently configured to use
version 0.77.0.

Updating the CI scanner configuration did not modify
the local Trivy installation.

## 47. Trivy GitHub Actions Integration

### 47.1. GitHub Action Selection

The selected GitHub Action was:

```yaml
uses: aquasecurity/trivy-action@v0.36.0
```

This action integrates Trivy execution into
GitHub Actions workflows.

The action handles operations such as:

- Scanner installation.
- Scanner configuration.
- Vulnerability database preparation.
- Image scanning.
- Result formatting.
- Exit status propagation.

The GitHub Action version and the Trivy executable
version are separate version identifiers.

### 47.2. Initial Security Gate Configuration

The initial security gate configuration was
equivalent to:

```yaml
- name: Scan production image with Trivy
  uses: aquasecurity/trivy-action@v0.36.0
  with:
    scan-type: 'image'
    image-ref: 'devops-go:ci'
    scanners: 'vuln'
    format: 'table'
    severity: 'HIGH,CRITICAL'
    vuln-type: 'os,library'
    ignore-unfixed: false
    exit-code: '1'
  env:
    TRIVY_IMAGE_SRC: docker
```

This listing describes the initial scanning policy.

An explicit scanner executable version was introduced
later in the lesson.

### 47.3. Scan Type

```yaml
scan-type: 'image'
```

This instructs Trivy to scan a container image.

The scan target is the production Docker image
created during the preceding CI build step.

The scanner is not merely inspecting the Dockerfile
as a text document.

It inspects supported content within the built image.

### 47.4. Image Reference

```yaml
image-ref: 'devops-go:ci'
```

This selects the temporary CI image.

The image was already built and validated by the
previous CI steps.

The scanner does not need to rebuild the application.

It scans the locally available image associated
with this reference.

### 47.5. Scanner Selection

```yaml
scanners: 'vuln'
```

This selects vulnerability scanning.

The configuration does not request every available
Trivy security scanner.

For example, the implemented policy did not include
a dedicated secret scanning or configuration
misconfiguration scanning stage.

A successful vulnerability scan must therefore be
interpreted within the configured scanner scope.

### 47.6. Report Format

```yaml
format: 'table'
```

This configures human-readable table output.

The results become visible in the GitHub Actions logs.

A table is convenient for interactive investigation.

Other formats can support automated report processing,
security dashboards and long-term vulnerability tracking.

The lesson did not introduce a separate persistent
SARIF or JSON vulnerability report artifact.

### 47.7. Severity Filtering

```yaml
severity: 'HIGH,CRITICAL'
```

The scanner reports vulnerabilities matching the
selected severity categories.

The CI security policy therefore focuses on HIGH
and CRITICAL findings.

LOW, MEDIUM and UNKNOWN severity findings are not
included in this configured reporting and failure policy.

Consequently, a successful scan does not establish
that the image contains zero vulnerabilities across
all severity categories.

### 47.8. Vulnerability Types

```yaml
vuln-type: 'os,library'
```

This includes operating system and supported
application library vulnerabilities.

Operating system scanning identifies issues associated
with packages installed in the Alpine runtime image.

Application library scanning can identify vulnerabilities
associated with application dependencies and supported
compiled binary metadata.

Both categories were important for this Go application.

### 47.9. Unfixed Vulnerabilities

```yaml
ignore-unfixed: false
```

This configuration does not exclude vulnerabilities
merely because a fixed package version is unavailable.

A HIGH or CRITICAL vulnerability can therefore cause
the security gate to fail even when no immediate
software upgrade is available.

The selected policy is stricter than a policy that
only blocks vulnerabilities with available fixes.

A production organization may require a documented
exception process for vulnerabilities that cannot
immediately be remediated.

No such exception was introduced during this lab.

### 47.10. Security Gate Exit Code

```yaml
exit-code: '1'
```

This configures Trivy to return exit status 1 when
matching vulnerability findings are present.

GitHub Actions interprets the non-zero exit status
as an unsuccessful step.

The subsequent ordinary CI steps do not execute.

The workflow did not configure continue-on-error
for the vulnerability scanning step.

The scanner was therefore a mandatory security gate.

Scanner execution errors can also cause the step to fail.

An unsuccessful scan must be investigated to distinguish
a policy violation from an operational scanner failure.

### 47.11. Docker Image Source

```yaml
env:
  TRIVY_IMAGE_SRC: docker
```

This directs Trivy to use the Docker image source.

The intended scan target is the image already
available through the runner's Docker engine.

This makes the image source explicit and avoids
unnecessary ambiguity with other supported image sources.

### 47.12. Security Gate Commit

The initial security scanning step was introduced in:

```text
7e3f2b1
```

The workflow was committed and pushed to the main branch.

The following CI execution performed the first
automated vulnerability scan of the production image.

## 48. First Automated Vulnerability Scan

### 48.1. Scanner Installation

The first automated scan used:

```text
Trivy GitHub Action: v0.36.0
Trivy executable: v0.70.0
```

The executable version was selected through the
action's default scanner version configuration.

An explicit executable version had not yet been
specified in the workflow.

### 48.2. Scanner Binary Cache

The first scanner installation encountered a
cache miss for:

```text
trivy-binary-v0.70.0-Linux-X64
```

The scanner executable therefore needed to be installed.

The resulting scanner binary cache contained
approximately:

```text
43,744,453 bytes
```

Caching the scanner executable can reduce repeated
installation overhead in subsequent workflow executions.

The cache is an execution optimization.

It is not a replacement for selecting an appropriate
scanner version.

### 48.3. Vulnerability Database Download

The first scan also encountered a vulnerability
database cache miss.

The vulnerability database was retrieved from:

```text
mirror.gcr.io/aquasec/trivy-db:2
```

The reported download size was approximately:

```text
148.81 MiB
```

The database download occurred on December 17, 2026.

The observed download interval was approximately:

```text
12:27:49Z - 12:27:54Z
```

The scanner required the vulnerability information
before completing the image analysis.

### 48.4. Operating System Detection

Trivy identified the runtime operating system as:

```text
Alpine Linux 3.24.4
```

The scanner identified 16 operating system packages.

This was consistent with the small Alpine runtime
environment created by the production Dockerfile.

### 48.5. Compiled Application Detection

Trivy also identified a Go application binary.

The detected application target was:

```text
app/server
```

The scanner was able to inspect supported Go binary
metadata and identify relevant compiled components.

This demonstrated that vulnerability scanning was
not limited to the Alpine package inventory.

### 48.6. First Scan Results

The first automated scan produced the following
reported results under the configured policy:

| Scan target | HIGH | CRITICAL |
|---|---:|---:|
| Alpine operating system packages | 0 | 0 |
| Compiled Go application | 6 | 0 |
| Total | 6 | 0 |

The operating system package scan passed the
configured severity policy.

The compiled Go application did not pass.

The vulnerabilities were associated with the
Go standard library version embedded in the binary.

The affected version reported by the scanner was:

```text
stdlib 1.27.4
```

### 48.7. Reported Vulnerability Identifiers

The historical scan output identified the following
six HIGH severity findings:

```text
CVE-2026-97044
CVE-2026-97047
CVE-2026-97048
CVE-2026-97049
CVE-2026-97050
CVE-2026-97053
```

The scanner reported Go 1.27.5 as a fixed version
for these findings.

Some findings also listed fixes in another Go
release series.

The selected remediation was to upgrade the
existing Go 1.27 release series to version 1.27.5.

These identifiers and classifications document the
historical scanner output from this lab.

They are not presented as an independently updated
vulnerability database assessment.

### 48.8. Scan Warnings

The initial scan displayed an operating system
end-of-life information warning.

A warning concerning the scanner's operating system
support information does not independently establish
that the detected operating system is actually
end of life.

The scanner also displayed information concerning
vendor-provided vulnerability severity classifications.

These messages were distinguished from the six
reported HIGH severity findings.

The actual policy violation was established by
the vulnerability findings and the scanner exit status.

### 48.9. Security Gate Failure

The first vulnerability scan returned:

```text
Exit status: 1
```

The reported scan duration was approximately:

```text
7878 milliseconds
```

GitHub Actions marked the security scanning step
as unsuccessful.

This was an actual vulnerability-related security
gate failure.

It was not an intentionally simulated vulnerability
or a manually forced scanner failure.

### 48.10. Historical Implementation Boundary

At the time of the first vulnerability scanning
failure, the complete image publishing job had
not yet been implemented.

The failed scan demonstrated that the configured
security gate rejected the image.

It did not independently demonstrate that an
already implemented ACR publishing job had been
prevented from running.

The delivery job dependency was introduced and
validated in subsequent implementation stages.

## 49. Vulnerability Root Cause Analysis

### 49.1. Initial Observation

The Alpine runtime package scan reported zero
HIGH and CRITICAL findings.

The compiled Go application scan reported six
HIGH findings.

This established that the relevant vulnerability
source was different from the installed Alpine
package inventory.

### 49.2. Compiled Go Standard Library

The Go application was compiled using the
Go builder image.

The production Dockerfile initially used:

```dockerfile
FROM golang:1.27.4-alpine AS builder
```

The Go compiler produced the application executable.

Relevant Go standard library code was incorporated
into the compiled application binary.

The binary was subsequently copied into the
Alpine runtime stage.

### 49.3. Multi-Stage Build Security Implications

```text
Go builder image
    |
    | Go compiler and standard library
    v
Compiled application binary
    |
    | COPY --from=builder
    v
Alpine runtime image
```

The final image did not contain the complete
Go development toolchain.

However, the compiled application could still
contain vulnerable Go standard library code.

Removing the compiler from the final image does
not automatically remove vulnerabilities embedded
in the compiled application.

### 49.4. Why Alpine Package Updates Were Insufficient

The runtime Dockerfile already executed:

```dockerfile
RUN apk upgrade --no-cache
```

This updates installed Alpine packages.

It does not rebuild the Go application using a
different Go compiler version.

The vulnerable Go standard library code was
associated with the compiled application binary.

The remediation therefore needed to occur in
the builder stage.

### 49.5. Selected Remediation Strategy

The selected strategy was:

1. Verify the availability of the patched Go image.
2. Update the production Dockerfile builder version.
3. Update the CI unit testing toolchain version.
4. Commit the changes.
5. Execute the complete CI pipeline again.
6. Verify that the vulnerability findings are resolved.

The vulnerability severity policy was not weakened.

The scanner exit code remained unchanged.

The findings were not hidden using an ignore file.

The application was rebuilt using the patched
Go toolchain.

## 50. Go Toolchain Security Remediation

### 50.1. Patched Image Availability

The patched Go image was inspected using:

```bash
docker manifest inspect golang:1.27.5-alpine
```

Command explanation:

- docker manifest inspect retrieves manifest information
  for the selected image reference.
- golang identifies the image repository.
- 1.27.5-alpine identifies the selected image tag.

The command was used to verify that the intended
patched image was available.

It did not execute a container.

### 50.2. Multi-Platform Image Manifest

The returned metadata described an OCI image index.

The index contained entries for several Linux
CPU architectures.

Observed platforms included:

```text
linux/amd64
linux/arm/v6
linux/arm/v7
linux/arm64/v8
linux/386
linux/ppc64le
linux/riscv64
linux/s390x
```

The output also contained entries with unknown
operating system and architecture values.

Such entries may represent additional artifact
metadata, including attestations.

Their exact content was not separately inspected.

They were therefore not treated as ordinary
runnable Linux platform images.

### 50.3. AMD64 Manifest Digest

The observed AMD64 manifest digest was:

```text
sha256:bb0124fdd77229d64a02467c0767f5b4f5909e3a16698c50044e5c9c972eddc5
```

This identified the platform-specific manifest
reported during the inspection.

It was not inserted into the Dockerfile.

The implementation continued to use the
versioned Go image tag.

### 50.4. Existing Go Version References

The relevant version references were located using:

```bash
grep -n 'golang:' \
  docker/multistage-lab/Dockerfile.production \
  .github/workflows/docker-ci-cd.yml
```

Command explanation:

- grep searches files for matching text.
- -n includes matching line numbers.
- golang: identifies the Go image references.
- The two file arguments restrict the search to
  the relevant production build and CI workflow.

The existing Go version appeared in both files.

Updating both references maintained consistency
between the testing and production build toolchains.

### 50.5. Version Replacement

The Go version was updated using:

```bash
sed -i \
  's/golang:1\.27\.4-alpine/golang:1.27.5-alpine/g' \
  docker/multistage-lab/Dockerfile.production \
  .github/workflows/docker-ci-cd.yml
```

Command explanation:

- sed performs text substitution.
- -i modifies the selected files in place.
- s defines the substitution operation.
- Escaped dots in the search expression match
  literal version separator characters.
- g replaces all matching occurrences on each line.
- The final two arguments identify the target files.

The previous Go image reference was:

```text
golang:1.27.4-alpine
```

The replacement was:

```text
golang:1.27.5-alpine
```

Only the production Dockerfile and the active
Docker CI/CD workflow were modified.

The older Dockerfile variants from previous
lessons were preserved.

### 50.6. Change Verification

The changes were inspected using:

```bash
git --no-pager diff -- \
  docker/multistage-lab/Dockerfile.production \
  .github/workflows/docker-ci-cd.yml

git diff --check

git diff --stat
```

The observed change summary contained:

```text
2 insertions
2 deletions
```

The two version references were replaced.

No security gate policy changes were introduced.

### 50.7. Remediation Commit

The remediation was committed in:

```text
d8ebdfd
```

The commit updated the Go toolchain references
to the patched version.

The changes were pushed to the main branch.

This triggered a new CI execution.

## 51. Security Validation After Remediation

### 51.1. New CI Execution

The updated workflow repeated the CI stages.

The application unit tests were executed using
Go 1.27.5.

The production image was rebuilt using the
updated builder image.

The resulting application binary was therefore
compiled using the patched Go toolchain.

The new image was inspected, started and
scanned again.

### 51.2. Scanner Binary Cache Hit

The second vulnerability scan still used
Trivy executable version 0.70.0.

The previously created scanner binary cache
was available.

The scanner installation benefited from a
cache hit.

This reduced the need to repeat the complete
scanner installation process.

### 51.3. Vulnerability Database Retrieval

The second scan encountered another vulnerability
database cache miss.

The database was downloaded again.

The reported download size was approximately:

```text
148.81 MiB
```

The observed download interval was:

```text
2026-12-17 12:38:46Z - 12:38:51Z
```

This demonstrated that a scanner binary cache
hit does not necessarily imply a vulnerability
database cache hit.

### 51.4. Successful Remediation Results

The second scan reported:

| Scan target | HIGH | CRITICAL |
|---|---:|---:|
| Alpine operating system packages | 0 | 0 |
| Compiled Go application | 0 | 0 |
| Total | 0 | 0 |

All six previously reported HIGH severity
findings were absent from the new scan results.

The configured security gate completed successfully.

The reported scan duration was approximately:

```text
5761 milliseconds
```

### 51.5. Before and After Comparison

| Property | Before remediation | After remediation |
|---|---|---|
| Go builder version | 1.27.4 | 1.27.5 |
| CI testing toolchain | 1.27.4 | 1.27.5 |
| Trivy executable | 0.70.0 | 0.70.0 |
| HIGH findings | 6 | 0 |
| CRITICAL findings | 0 | 0 |
| Security policy | HIGH,CRITICAL | HIGH,CRITICAL |
| Security gate | Failed | Passed |

The observed improvement was achieved without
weakening the configured vulnerability policy.

The remediation changed the affected software
version rather than suppressing the findings.

### 51.6. Security Validation Interpretation

The successful scan established that the rebuilt
image satisfied the configured vulnerability
policy at the time of scanning.

It did not establish that:

- The image contained no LOW or MEDIUM findings.
- The image contained no unknown vulnerabilities.
- Every application dependency was exhaustively analyzed.
- Future vulnerability database updates would report
  the same result.
- The image was secure against every possible attack.

The result must be interpreted within the scanner,
database, image and policy context.

## 52. Trivy Scanner Version Management

### 52.1. Action Version Versus Scanner Version

The workflow referenced:

```yaml
uses: aquasecurity/trivy-action@v0.36.0
```

However, the execution logs showed:

```text
Trivy version: 0.70.0
```

The GitHub Action version did not directly
correspond to the Trivy executable version.

The action defined its own default scanner
version.

### 52.2. Action Configuration Inspection

The action's published configuration was inspected.

```bash
curl -fsSL \
  https://raw.githubusercontent.com/aquasecurity/trivy-action/v0.36.0/action.yaml \
  | grep -A 6 -E '^  version:'
```

Command explanation:

- curl retrieves content from the supplied URL.
- -f returns a failure for applicable HTTP errors.
- -s suppresses ordinary progress output.
- -S displays errors despite silent mode.
- -L follows HTTP redirects.
- The pipe passes the downloaded text to grep.
- grep -A 6 displays the matching line and six
  subsequent lines.
- -E enables extended regular expressions.
- The search expression selects the version input
  declaration in the action configuration.

The inspection established that the selected
action defaulted to Trivy version 0.70.0.

### 52.3. Explicit Scanner Version Selection

The workflow was updated to explicitly select:

```yaml
version: 'v0.77.0'
```

This made the scanner executable version
visible in the workflow configuration.

The selected version was newer than the
previous default version.

The action itself remained at version 0.36.0.

### 52.4. Scanner Version Insertion

The version input was inserted using:

```bash
sed -i \
  "/^          scan-type: 'image'$/i\          version: 'v0.77.0'" \
  .github/workflows/docker-ci-cd.yml
```

Command explanation:

- sed modifies the workflow file.
- -i applies the modification in place.
- The search expression identifies the existing
  scan-type input line.
- The caret anchors the match to the beginning
  of the line.
- The dollar sign anchors the match to the end
  of the line.
- The i operation inserts a new line before
  the matching line.

The indentation was selected to match the
existing YAML with-input configuration.

YAML indentation determines the structure
of the configuration.

Incorrect indentation can produce an invalid
workflow or change its interpretation.

### 52.5. Final Security Gate Configuration

The final scanning configuration was equivalent to:

```yaml
- name: Scan production image with Trivy
  uses: aquasecurity/trivy-action@v0.36.0
  with:
    version: 'v0.77.0'
    scan-type: 'image'
    image-ref: 'devops-go:ci'
    scanners: 'vuln'
    format: 'table'
    severity: 'HIGH,CRITICAL'
    vuln-type: 'os,library'
    ignore-unfixed: false
    exit-code: '1'
  env:
    TRIVY_IMAGE_SRC: docker
```

The security policy remained unchanged.

Only the explicit scanner executable version
was added.

### 52.6. Scanner Version Commit

The scanner version change was committed as:

```text
43080f4 ci(docker): pin Trivy scanner version to v0.77.0
```

The workflow was pushed to the main branch.

A new CI execution was triggered.

### 52.7. Execution Log Correlation

When investigating a configuration change, the
execution logs must correspond to the correct
workflow run and Git commit.

An earlier scan log was initially inspected
again during the scanner version verification.

That earlier log still reported version 0.70.0.

The correct workflow run associated with
commit 43080f4 was subsequently inspected.

It confirmed that the explicit scanner
version configuration was working.

No scanner cache deletion was required.

The relevant workflow execution was:

```text
Run number: 7
Commit: 43080f4
```

The historical job URL was:

```text
https://github.com/Tomislav89/azure-learning-labs/actions/runs/50055410358/job/154312246257
```

### 52.8. Scanner Installation Verification

The correct workflow logs confirmed:

```text
Trivy version: 0.77.0
```

The setup process used the setup-trivy action.

The observed setup action commit was:

```text
3fb12ec12f41e471780db15c232d5dd185dcb514
```

The observed Trivy source revision was:

```text
75c4dc0f45c5d7ffd05ae26df1e0c666787bdf2a
```

The scanner executable was installed under:

```text
/home/runner/.local/bin/trivy-bin/trivy
```

The installation directory was added to the
runner's executable search path.

### 52.9. PATH Environment Variable

PATH is an environment variable containing
directories searched when executing commands.

When a directory is added to PATH, an executable
within that directory can be invoked using its
command name rather than its complete path.

The scanner setup process made the installed
Trivy executable available to subsequent
workflow operations.

### 52.10. Version-Specific Binary Cache

The updated scanner used the cache key:

```text
trivy-binary-v0.77.0-Linux-X64
```

The previous scanner used:

```text
trivy-binary-v0.70.0-Linux-X64
```

The version difference resulted in a different
scanner binary cache key.

The new scanner installation encountered a
cache miss.

The new binary cache was subsequently saved.

Its reported size was:

```text
48,579,910 bytes
```

The observed setup duration was approximately:

```text
4500 milliseconds
```

### 52.11. Vulnerability Database Cache Hit

The same workflow execution restored the
vulnerability database cache.

The observed cache key was:

```text
cache-trivy-2026-12-17
```

The reported cache size was:

```text
110,725,774 bytes
```

The database cache restoration took approximately:

```text
4661 milliseconds
```

A complete vulnerability database download
was not required during this scan.

The scanner executable cache and vulnerability
database cache were therefore demonstrated
as separate caching mechanisms.

## 53. Final Trivy Security Validation

### 53.1. Final Scanner Results

The explicitly selected Trivy 0.77.0 scanner
analyzed the production image.

The observed scan targets remained:

- Alpine Linux 3.24.4.
- 16 operating system packages.
- One detected Go application binary.
- Application target app/server.

The reported results were:

| Scan target | HIGH | CRITICAL |
|---|---:|---:|
| Alpine operating system packages | 0 | 0 |
| Compiled Go application | 0 | 0 |

The security gate completed successfully.

### 53.2. Observed Scan Timing

The recorded scan durations were:

| Execution | Scanner version | Scan duration |
|---|---|---:|
| Initial failed scan | 0.70.0 | 7878 ms |
| Successful remediated scan | 0.70.0 | 5761 ms |
| Explicitly versioned scan | 0.77.0 | 436 ms |

The final observed scan operation was approximately
94.5 percent shorter than the first scan operation.

The calculation is:

```text
(7878 - 436) / 7878 * 100
```

This comparison describes the recorded scan
operation durations.

It is not a controlled scanner performance benchmark.

The final execution benefited from a restored
vulnerability database cache.

The executions also differed in scanner version,
image content and initialization conditions.

The shorter duration cannot therefore be attributed
exclusively to the newer scanner executable.

### 53.3. Complete Workflow Duration

The successful scanner version validation run
completed in approximately:

```text
56 seconds
```

The complete workflow duration included other
operations beyond vulnerability scanning.

Examples include:

- Runner initialization.
- Repository checkout.
- Go toolchain preparation.
- Application unit testing.
- Production image building.
- Image inspection.
- Container smoke testing.
- Scanner setup.
- Cache restoration.
- Post-step cleanup.

The vulnerability scan duration must not be
confused with the complete workflow duration.

### 53.4. Version Pinning Limitations

The explicit version input improved control
over the selected Trivy executable version.

However, the GitHub Action was still referenced
using a version tag.

The scanner version was also selected through
a release version identifier rather than an
independently verified immutable binary digest.

The vulnerability database remained dynamic.

The configuration was therefore more explicit,
but it was not a fully immutable security
scanning environment.

A production implementation could additionally
consider immutable action commit references and
verified scanner release artifacts.

## 54. Security Remediation Workflow

### 54.1. Implemented Remediation Process

The lesson demonstrated the following security
remediation process:

```mermaid
flowchart TD
    A[Build application image] --> B[Scan image]
    B --> C[Six HIGH findings]
    C --> D[Identify affected Go standard library]
    D --> E[Inspect patched Go image]
    E --> F[Update builder and test toolchain]
    F --> G[Commit and push]
    G --> H[Repeat complete CI pipeline]
    H --> I[Zero HIGH and CRITICAL findings]
    I --> J[Security gate passes]
```

The important outcome was not merely obtaining
a successful scanner result.

The lesson demonstrated how to investigate the
affected component and remediate the actual
software version.

### 54.2. Remediation Versus Suppression

Remediation changes the affected software or
configuration to address the vulnerability.

Suppression changes how a finding is reported
or evaluated by the security policy.

Examples of suppression may include:

- Excluding a vulnerability identifier.
- Ignoring unfixed vulnerabilities.
- Reducing the selected severity categories.
- Allowing the security step to fail without
  failing the workflow.

Suppression can be appropriate in a controlled
risk exception process.

However, it does not independently remove
the underlying vulnerability.

No vulnerability suppression was introduced
during this lesson.

### 54.3. Continuous Security Validation

A successful vulnerability scan is a
point-in-time assessment.

New vulnerabilities can be disclosed after
an image has been built and published.

A previously successful image can therefore
require remediation later.

Production security processes may include:

- Scheduled image rescanning.
- Dependency update automation.
- Base image update automation.
- Vulnerability exception tracking.
- Registry-side security monitoring.
- Image signing and provenance.
- Software Bill of Materials generation.

These additional security lifecycle mechanisms
were not implemented in this lesson.

## 55. Docker Image Versioning

### 55.1. Versioning Objective

After successful application and security
validation, the production image required
a meaningful version identifier.

The temporary CI image used:

```text
devops-go:ci
```

This tag identifies the image within the
current CI execution environment.

It does not uniquely identify the source
code revision associated with the image.

A Git commit SHA was selected as the
published image version.

### 55.2. Git Commit Identity

A Git commit identifies a specific version
of repository history.

A commit contains information associated with:

- Repository tree content.
- Parent commit references.
- Author information.
- Committer information.
- Commit message.

The commit identifier is derived from the
commit object.

A Git commit SHA identifies the source
revision used by the pipeline.

It is not a digest of the resulting Docker image.

### 55.3. Full Commit SHA Inspection

The current commit identifier was inspected.

```bash
git rev-parse HEAD
```

Command explanation:

- git rev-parse resolves Git revision references.
- HEAD identifies the current checked-out commit.

The observed full commit SHA during the
local versioning exercise was:

```text
43080f4dabbc1e24ab44e89a31cd01122d372ab1
```

### 55.4. Short Commit SHA Inspection

The abbreviated commit identifier was inspected.

```bash
git rev-parse --short HEAD
```

Observed result:

```text
43080f4
```

The short SHA is useful for human-readable
commit history.

The complete SHA provides a more explicit
source revision identifier.

The pipeline selected the complete SHA for
the published image tag.

### 55.5. Repository Baseline Inspection

The versioning exercise also inspected:

```bash
git status

git log -5 --oneline
```

The repository was on the main branch.

The working tree was clean.

This established the local source revision
context before constructing the image reference.

## 56. Git SHA Image Reference Construction

### 56.1. Git SHA Variable

The local Git commit SHA was captured using:

```bash
GIT_SHA=$(git rev-parse HEAD)
```

The command substitution executes git rev-parse.

The returned commit identifier is assigned
to the GIT_SHA shell variable.

### 56.2. Image Repository Variable

```bash
IMAGE_NAME="devops-go"
```

This identifies the Docker image repository.

It does not contain the registry hostname
or version tag.

### 56.3. Image Tag Variable

```bash
IMAGE_TAG="$GIT_SHA"
```

The IMAGE_TAG variable receives the complete
Git commit identifier.

The tag therefore associates the image
reference with a source revision.

### 56.4. Registry Login Server Variable

```bash
ACR_LOGIN_SERVER="acrdockercicdlab2026.azurecr.io"
```

This identifies the destination registry
login server.

The registry hostname is part of the
fully qualified Docker image reference.

### 56.5. Complete Image Reference

```bash
FULL_IMAGE_NAME="${ACR_LOGIN_SERVER}/${IMAGE_NAME}:${IMAGE_TAG}"
```

The resulting reference combines:

```text
Registry login server
    +
Repository name
    +
Version tag
```

The braces delimit Bash variable names.

The slash separates the registry hostname
from the repository name.

The colon separates the repository name
from the tag.

### 56.6. Variable Inspection

The constructed values were inspected.

```bash
echo "$GIT_SHA"

echo "$IMAGE_NAME"

echo "$IMAGE_TAG"

echo "$ACR_LOGIN_SERVER"

echo "$FULL_IMAGE_NAME"
```

The resulting fully qualified image reference was:

```text
acrdockercicdlab2026.azurecr.io/devops-go:43080f4dabbc1e24ab44e89a31cd01122d372ab1
```

The local exercise constructed and inspected
the image reference.

It did not tag the old local production
image with the new Git commit SHA.

### 56.7. Source Revision Accuracy

The locally available production image had
been built during an earlier Docker lesson.

Assigning the current Git commit SHA to
that older image could incorrectly imply
that it had been built from the current
source revision.

The versioning exercise therefore avoided
relabeling the old local image.

The actual SHA-based image tag was assigned
inside the CI pipeline to the newly built
and validated image.

## 57. GitHub Actions Execution Variables

### 57.1. GITHUB_SHA

GitHub Actions provides the GITHUB_SHA
environment variable.

It identifies the commit associated with
the workflow event.

The CI workflow used:

```bash
IMAGE_TAG="$GITHUB_SHA"
```

For the eligible main branch push event,
this value identified the pushed source
revision used by the workflow.

For pull request events, GITHUB_SHA may
identify a generated pull request merge
commit rather than the contributor's
original branch head commit.

This distinction is important when
designing artifact versioning strategies.

### 57.2. GITHUB_REF

GITHUB_REF identifies the relevant Git
reference associated with the event.

For a push to main, the expected value is:

```text
refs/heads/main
```

A pull request workflow can have a
different reference format.

The workflow used the GitHub expression
context to determine delivery eligibility.

### 57.3. GITHUB_REF_NAME

GITHUB_REF_NAME provides the shorter
reference name associated with the event.

For a main branch push, this is normally:

```text
main
```

The exact value depends on the event type.

### 57.4. GITHUB_REPOSITORY

GITHUB_REPOSITORY identifies the repository
associated with the workflow execution.

For this lab, the repository was:

```text
Tomislav89/azure-learning-labs
```

### 57.5. GITHUB_RUN_ID

GITHUB_RUN_ID identifies a workflow run.

It is useful for correlating logs, artifacts
and workflow execution metadata.

A rerun of an existing workflow run does not
necessarily receive a different run ID.

The run attempt is a separate execution
property.

### 57.6. GITHUB_RUN_NUMBER

GITHUB_RUN_NUMBER identifies the sequential
run number associated with a particular
workflow.

It is useful for human-readable workflow
execution tracking.

It is not a source code commit identifier.

### 57.7. GITHUB_WORKSPACE

GITHUB_WORKSPACE identifies the repository
workspace on the runner.

It was previously used to construct the
application source bind mount for Go tests.

### 57.8. GITHUB_EVENT_NAME

GITHUB_EVENT_NAME identifies the event
that triggered the workflow.

Relevant values include:

```text
push
pull_request
workflow_dispatch
```

The equivalent GitHub Actions expression
context was used to restrict delivery
to eligible main branch push events.

### 57.9. Variable Summary

| Variable | Purpose |
|---|---|
| GITHUB_SHA | Source revision associated with the event |
| GITHUB_REF | Full Git reference |
| GITHUB_REF_NAME | Short reference name |
| GITHUB_REPOSITORY | Repository identity |
| GITHUB_RUN_ID | Workflow run identity |
| GITHUB_RUN_NUMBER | Sequential workflow run number |
| GITHUB_WORKSPACE | Runner repository workspace |
| GITHUB_EVENT_NAME | Triggering event type |

The variables are provided by GitHub Actions.

They do not require manual configuration
as repository variables.

## 58. Automated Docker Image Versioning

### 58.1. Versioning Step

The CI pipeline introduced a dedicated
image versioning step after the Trivy scan.

The implemented logic was equivalent to:

```bash
IMAGE_NAME="devops-go"
IMAGE_TAG="$GITHUB_SHA"
ACR_LOGIN_SERVER="acrdockercicdlab2026.azurecr.io"

FULL_IMAGE_NAME="${ACR_LOGIN_SERVER}/${IMAGE_NAME}:${IMAGE_TAG}"

echo "Git SHA: $GITHUB_SHA"
echo "Source image: ${IMAGE_NAME}:ci"
echo "Versioned image: $FULL_IMAGE_NAME"

docker tag "${IMAGE_NAME}:ci" "$FULL_IMAGE_NAME"

docker image ls "$ACR_LOGIN_SERVER/$IMAGE_NAME"

SOURCE_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "${IMAGE_NAME}:ci")

VERSIONED_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "$FULL_IMAGE_NAME")

echo "Source image ID: $SOURCE_IMAGE_ID"
echo "Versioned image ID: $VERSIONED_IMAGE_ID"

if [ "$SOURCE_IMAGE_ID" != "$VERSIONED_IMAGE_ID" ]; then
  echo "Image identity validation failed"
  exit 1
fi

echo "Image identity validation passed"
```

This listing documents the implemented versioning
behavior.

Exact variable names and output messages should
be checked against the committed workflow file.

### 58.2. Docker Tag Operation

```bash
docker tag "${IMAGE_NAME}:ci" "$FULL_IMAGE_NAME"
```

The docker tag command creates another reference
to an existing Docker image.

The first argument identifies the source image.

The second argument defines the new image reference.

The operation does not rebuild the application.

It does not create an independent copy of every
image filesystem layer.

It associates another name and tag with the
existing image content.

### 58.3. Registry Authentication Is Not Required for Tagging

The target image reference contains an Azure
Container Registry hostname.

However, the docker tag operation is local
to the runner's Docker engine.

It does not communicate with the remote
registry merely because the reference
contains a registry hostname.

Azure authentication is therefore not
required during this versioning operation.

Authentication is required later when
the image is actually pushed to ACR.

### 58.4. Source and Versioned Image References

Conceptually:

```text
devops-go:ci
       |
       v
Docker image content
       ^
       |
acrdockercicdlab2026.azurecr.io/devops-go:<git-sha>
```

Both references identify the same locally
available image after successful tagging.

This relationship was validated using
Docker image identifiers.

### 58.5. Image Identity Validation

The original image identifier was retrieved.

```bash
SOURCE_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "${IMAGE_NAME}:ci")
```

The versioned image identifier was retrieved.

```bash
VERSIONED_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "$FULL_IMAGE_NAME")
```

The two values were compared.

```bash
if [ "$SOURCE_IMAGE_ID" != "$VERSIONED_IMAGE_ID" ]; then
  echo "Image identity validation failed"
  exit 1
fi
```

The != operator performs a string inequality
comparison in this shell conditional.

A mismatch causes the versioning step
to fail.

A successful comparison establishes that
the two references identify the same
local image configuration.

### 58.6. Versioning Commit

The versioning step was introduced in:

```text
3083b44 ci(docker): implement Git SHA image versioning
```

The workflow modification added 33 lines.

The commit was pushed to the main branch.

The subsequent CI execution validated the
versioning operation.

## 59. Observed Automated Versioning Results

### 59.1. Source Revision

The successful versioning execution used:

```text
3083b4428a63f1e9627089bd4aab3fa9bdbff27b
```

This was the full Git SHA associated with
the workflow execution.

### 59.2. Source Image Reference

```text
devops-go:ci
```

This was the newly built and validated
production image.

### 59.3. Versioned Image Reference

```text
acrdockercicdlab2026.azurecr.io/devops-go:3083b4428a63f1e9627089bd4aab3fa9bdbff27b
```

The image reference included the complete
source revision identifier.

### 59.4. Image Identity Comparison

Both references reported the same image ID:

```text
sha256:d468e23aac13aa9dfcc93b7e0fe97bc98d5098678de288d8c887a4690cb6ce62
```

The identity comparison passed.

The versioned image was therefore associated
with the same image configuration as the
previously validated CI image.

### 59.5. Reported Image Size

The Docker image listing reported approximately:

```text
Disk usage: 37.4 MB
Content size: 12 MB
```

These values describe different Docker
storage metrics.

The image tagging operation did not
require rebuilding the application.

The listing did not establish that each
tag consumed an independent complete
copy of the image storage.

### 59.6. Versioning Execution Boundary

At this implementation stage, the
versioned image remained in the CI
runner's Docker engine.

It was not yet published to Azure
Container Registry.

The successful tagging operation was
not treated as proof of registry
publishing.

The subsequent artifact transfer and
delivery stages implemented that capability.

## 60. Docker Tags, Image IDs and Digests

### 60.1. Docker Tag

A Docker tag is a human-readable reference
associated with an image.

Examples:

```text
devops-go:ci
devops-go:production
devops-go:1.0.0
devops-go:3083b4428a63f1e9627089bd4aab3fa9bdbff27b
```

Tags can communicate version information,
environment information or another naming
convention.

A tag is not inherently immutable.

An authorized registry operation may
associate the same tag with different
image content.

### 60.2. Git SHA Tag

A Git SHA-based tag provides a relationship
between the image reference and the
source code revision.

Benefits include:

- Source revision traceability.
- Easier correlation with CI logs.
- Explicit version identification.
- Reduced reliance on ambiguous latest tags.
- Improved rollback selection when previous
  versions remain available.

However, the Git SHA tag is still a Docker
tag.

The registry must enforce additional controls
if tag immutability is required.

### 60.3. Docker Image ID

The Docker image ID identifies the local
image configuration.

It is commonly represented as a SHA256
digest.

Example:

```text
sha256:d468e23aac13aa9dfcc93b7e0fe97bc98d5098678de288d8c887a4690cb6ce62
```

The image configuration contains metadata
associated with the image.

Its content includes references to the
image filesystem layer identities.

The image ID is not a Git commit SHA.

### 60.4. Registry Manifest Digest

A registry manifest digest identifies the
content of a registry manifest.

A manifest describes image components,
including references to configuration
and filesystem layer blobs.

An OCI image index can also have its own
digest and reference multiple manifests.

A registry digest-based image reference
has the following form:

```text
registry.example.com/repository@sha256:<digest>
```

The digest identifies specific registry
content rather than a mutable tag.

### 60.5. Image ID Versus Manifest Digest

The image configuration and registry
manifest are different objects.

Their digests generally identify different
content.

The local image ID must not automatically
be interpreted as the registry manifest digest.

Registry operations and Docker storage
implementations can expose different
digest-related values.

The exact object represented by a digest
must be established before comparing it
with another digest.

### 60.6. Archive Checksum

A Docker image can also be exported into
a TAR archive.

A SHA256 checksum can be calculated over
the complete archive file.

That checksum identifies the archive's
byte content.

It is not automatically equivalent to:

- The Git commit SHA.
- The Docker image ID.
- The registry manifest digest.
- The GitHub artifact ZIP digest.

Archive checksum validation was introduced
during the subsequent artifact transfer stage.

### 60.7. Identifier Comparison

| Identifier | Identifies |
|---|---|
| Git commit SHA | Source code revision |
| Docker tag | Named image reference |
| Docker image ID | Local image configuration identity |
| Registry manifest digest | Registry manifest content |
| OCI index digest | OCI index content |
| TAR SHA256 checksum | Complete TAR archive bytes |
| GitHub artifact digest | Uploaded artifact archive content |

These identifiers are related through the
delivery process but are not interchangeable.

### 60.8. Same Commit Does Not Guarantee Same Image

Building the same Git commit more than
once does not necessarily produce the
same Docker image.

Potential differences include:

- Mutable base image tags.
- Updated Alpine package repositories.
- Changed build tooling.
- Build timestamps.
- External dependency changes.

The Git commit SHA identifies the source
revision.

It does not independently guarantee
reproducible image construction.

The build-once artifact transfer strategy
addresses the risk of rebuilding between
CI and CD within one workflow execution.

### 60.9. Versioning and Rollback

A registry containing multiple versioned
images can support selection of an
earlier application version.

For example:

```text
devops-go:<previous-git-sha>
devops-go:<current-git-sha>
```

A deployment system can select the
required image version.

Digest-based deployment references can
provide stronger content identity.

The lesson published only one final
image version to the temporary registry.

A complete multi-version deployment
rollback was not implemented or tested.

## 61. Container Security and Versioning Summary

### 61.1. Completed Security Activities

- [x] Inspect local Trivy installation.
- [x] Introduce automated Trivy scanning.
- [x] Configure HIGH and CRITICAL severity filtering.
- [x] Include operating system and library vulnerabilities.
- [x] Configure mandatory security gate failure.
- [x] Observe an actual vulnerability-related CI failure.
- [x] Identify the affected Go standard library version.
- [x] Inspect the patched Go image manifest.
- [x] Update the production builder image.
- [x] Update the CI testing toolchain.
- [x] Rebuild and rescan the application image.
- [x] Verify remediation of six reported HIGH findings.
- [x] Inspect the action's default scanner version.
- [x] Configure an explicit scanner executable version.
- [x] Verify scanner installation and cache behavior.
- [x] Verify the final successful vulnerability scan.

### 61.2. Completed Versioning Activities

- [x] Inspect the current full Git commit SHA.
- [x] Inspect the abbreviated Git commit SHA.
- [x] Construct a fully qualified registry image reference.
- [x] Understand GitHub Actions execution variables.
- [x] Implement automated Git SHA-based image tagging.
- [x] Compare original and versioned image identifiers.
- [x] Verify that tagging preserves image identity.
- [x] Distinguish Git SHA, Docker tag and image digest.

### 61.3. Security and Versioning Git History

| Commit | Implementation |
|---|---|
| 7e3f2b1 | Introduce Trivy vulnerability scanning |
| d8ebdfd | Remediate the affected Go toolchain version |
| 43080f4 | Select Trivy scanner version v0.77.0 |
| 3083b44 | Implement Git SHA image versioning |

### 61.4. Final Security State

The final CI configuration used:

```text
Go toolchain: 1.27.5
Alpine runtime: 3.24.4
Trivy action: v0.36.0
Trivy scanner: v0.77.0
Severity policy: HIGH,CRITICAL
Vulnerability types: os,library
Ignore unfixed vulnerabilities: false
Security gate exit code: 1
```

The observed final vulnerability scan
reported zero HIGH and CRITICAL findings.

The result was a point-in-time assessment
under the selected scanning policy.

### 61.5. Next Implementation Stage

The production image was now:

- Successfully tested.
- Successfully built.
- Successfully inspected.
- Successfully executed.
- Successfully scanned.
- Associated with its source revision.
- Assigned a registry-qualified image reference.

The next implementation stage needed to
transfer this exact validated image from
the CI runner to the CD runner.

The delivery job would then authenticate
to Azure and publish the image without
rebuilding it.


## 62. Docker Image Artifact Transfer

### 62.1. Artifact Transfer Objective

The CI pipeline had successfully produced a tested,
scanned and versioned Docker image.

However, the Continuous Delivery job would execute
on a separate GitHub-hosted runner.

The Docker image stored on the CI runner would not
automatically exist on the delivery runner.

An explicit artifact transfer mechanism was required.

The objective was to transfer the already validated
image without rebuilding the application.

### 62.2. Independent Runner Architecture

```text
CI Runner
    |
    +-- Application source code
    +-- Go testing environment
    +-- Docker build environment
    +-- Validated production image
    |
    v
GitHub Actions Artifact Storage
    |
    v
CD Runner
    |
    +-- Downloaded image archive
    +-- Loaded production image
    +-- Azure authentication context
    +-- Registry publishing operation
```

Each runner has an independent filesystem and
Docker image store.

The artifact storage provides an intermediate
transfer mechanism between these environments.

### 62.3. Build Once, Deliver the Same Image

The delivery job does not execute docker build.

Instead, the CI job exports its validated image.

The delivery job downloads and loads that image.

This prevents a second build from introducing
different base image content, package versions
or other build-time changes.

The implemented approach preserves the image
identity within a single pipeline execution.

## 63. Docker Save, Load, Export and Import

### 63.1. Docker Save

The docker save command exports Docker image
content into an archive.

Illustrative syntax:

```bash
docker save --output image.tar repository:tag
```

The resulting archive can contain:

- Image configuration.
- Filesystem layers.
- Image manifest information.
- Repository and tag references.
- Additional image format metadata.

The archive can be transferred to another
Docker environment.

### 63.2. Docker Load

The docker load command restores Docker image
content from an archive.

Illustrative syntax:

```bash
docker load --input image.tar
```

The command imports the archived image content
into the receiving Docker engine.

The saved repository and tag references can
also be restored.

### 63.3. Docker Export

Docker export operates on a container rather
than an image.

Illustrative syntax:

```bash
docker export --output container-filesystem.tar container-name
```

The operation exports the container filesystem.

It does not preserve the complete original
image layer history and configuration.

Mounted volume content is not exported as
ordinary container filesystem content.

### 63.4. Docker Import

Docker import creates an image from a
filesystem archive.

Illustrative syntax:

```bash
docker import container-filesystem.tar repository:tag
```

The resulting image does not automatically
reconstruct the complete original image
configuration and layer history.

Additional image configuration may need
to be supplied.

### 63.5. Command Comparison

| Command | Input | Purpose |
|---|---|---|
| docker save | Docker image | Preserve image content and metadata in an archive |
| docker load | Saved image archive | Restore archived Docker image |
| docker export | Docker container | Export container filesystem |
| docker import | Filesystem archive | Create an image from filesystem content |

The selected CI/CD mechanism was docker save
combined with docker load.

Docker export and docker import were not
appropriate for preserving the validated
production image identity.

## 64. Local Artifact Transfer Exercise

### 64.1. Exercise Purpose

Before implementing the artifact transfer
inside GitHub Actions, the image archive
mechanism was examined locally.

The exercise used the existing local image:

```text
devops-go:production
```

This image originated from a previous
Docker lesson.

It was not the newly built CI image.

The local exercise was used to understand
archive creation, metadata, checksum validation
and image loading.

### 64.2. Local Environment Inspection

The following commands inspected the
existing environment:

```bash
docker image ls devops-go

docker ps -a

df -h /tmp
```

Command explanation:

- docker image ls lists matching Docker images.
- docker ps -a lists running and stopped containers.
- df displays filesystem capacity information.
- -h presents storage values in human-readable units.
- /tmp identifies the filesystem location relevant
  to the temporary archive exercise.

Eight existing devops-go images were present.

One unrelated stopped hello-world container
was also present.

No active application container was required.

The filesystem containing /tmp reported
approximately 935 GB of available capacity.

### 64.3. Temporary Directory Creation

A dedicated temporary directory was created.

```bash
LAB_DIR=$(mktemp -d /tmp/docker-transfer-lab.XXXXXX)

echo "$LAB_DIR"

ls -ld "$LAB_DIR"
```

Command explanation:

- mktemp creates a temporary file or directory.
- -d requests directory creation.
- The XXXXXX suffix is replaced with generated
  characters.
- Command substitution captures the generated path.
- echo displays the selected path.
- ls -ld displays information about the directory
  itself rather than listing its contents.

The observed directory was:

```text
/tmp/docker-transfer-lab.U4TKOc
```

The directory was owned by the local user.

Its permissions were:

```text
drwx------
```

These permissions restricted ordinary directory
access to the owner.

The unique temporary directory reduced the risk
of overwriting unrelated files.

### 64.4. Original Image Identity

The existing production image ID was captured.

```bash
ORIGINAL_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  devops-go:production)

echo "$ORIGINAL_IMAGE_ID"
```

Observed image ID:

```text
sha256:2784a6d293805211439605e2d663d5746ee81875eeb0123fa3fdd006fbd7172c
```

The identifier was retained for comparison
after the image loading operation.

### 64.5. Image Archive Creation

The production image was exported.

```bash
docker save \
  --output "$LAB_DIR/production-image.tar" \
  devops-go:production
```

Command explanation:

- docker save exports the selected image.
- --output identifies the destination archive.
- LAB_DIR contains the generated temporary directory.
- production-image.tar is the archive filename.
- devops-go:production identifies the source image.

The operation did not delete the original image.

The image remained available in the local
Docker engine.

### 64.6. Archive Inspection

The archive was inspected using:

```bash
ls -lh "$LAB_DIR/production-image.tar"

file "$LAB_DIR/production-image.tar"

sha256sum "$LAB_DIR/production-image.tar"
```

Command explanation:

- ls -lh displays file metadata and a readable size.
- file identifies the detected file format.
- sha256sum calculates a SHA256 checksum over
  the complete file content.

Observed archive properties:

```text
Filename: production-image.tar
Reported size: 24M
Detected format: POSIX tar archive
Permissions: -rw-------
```

The observed archive checksum was:

```text
bce77f11743437344d9eaec8772a11e296c9da4f21cda886008236428a7b0edc
```

The checksum described the archive bytes.

It was different from the original Docker image ID.

## 65. Docker Image Archive Structure

### 65.1. Archive Content Listing

The archive contents were listed without
extracting the complete archive.

```bash
tar -tf "$LAB_DIR/production-image.tar"
```

Command explanation:

- tar operates on TAR archives.
- -t lists archive entries.
- -f identifies the archive file.

The observed archive included:

```text
blobs/
blobs/sha256/
index.json
manifest.json
oci-layout
repositories
```

The blobs/sha256 directory contained
12 content-addressed objects.

The archive contained both Docker-oriented
and OCI-oriented metadata.

The exact archive structure can vary
between Docker versions and storage
implementations.

### 65.2. Content-Addressed Storage

Content-addressed storage identifies objects
using digests derived from their content.

A conceptual object path is:

```text
blobs/sha256/<content-digest>
```

The filename represents the object's
SHA256 identity.

Different metadata objects can reference
the same stored content.

This reduces unnecessary duplication
and supports content integrity verification.

The presence of 12 blob objects did not
mean that the image contained 12 filesystem
layers.

Some blobs represented configuration or
other image metadata.

Not every blob was separately classified
during the exercise.

### 65.3. Docker Manifest Inspection

The Docker-oriented manifest was inspected.

```bash
tar -xOf "$LAB_DIR/production-image.tar" manifest.json \
  | python3 -m json.tool
```

Command explanation:

- -x selects archive extraction.
- -O sends extracted file content to standard output.
- -f identifies the archive file.
- manifest.json selects the specific archive entry.
- The pipe transfers the JSON text to Python.
- python3 -m json.tool parses and formats the JSON.

The command did not extract the entire
archive into the current directory.

The inspected manifest contained information
associated with:

- Image configuration.
- Repository tags.
- Filesystem layers.
- Layer source descriptors.

### 65.4. Manifest Configuration Reference

The manifest referenced an image configuration
blob associated with the original image ID.

Conceptually:

```text
Config:
  blobs/sha256/2784a6d293805211439605e2d663d5746ee81875eeb0123fa3fdd006fbd7172c
```

The configuration blob described the
image metadata.

The manifest also contained:

```text
RepoTags:
  devops-go:production
```

This explained how docker load could
restore the saved image reference.

### 65.5. Filesystem Layers

The inspected manifest described five
filesystem layers.

The observed layer sizes were:

| Layer purpose | Uncompressed size |
|---|---:|
| Alpine base filesystem | 8713728 bytes |
| Alpine package upgrades | 7479808 bytes |
| Application user and group creation | 9728 bytes |
| Working directory creation | 1536 bytes |
| Compiled application binary | 8604672 bytes |

The total reported layer content was:

```text
24809472 bytes
```

The layer descriptors used the media type:

```text
application/vnd.oci.image.layer.v1.tar
```

These were uncompressed layer content sizes.

They should not be directly equated with
compressed registry transfer sizes.

The complete TAR archive also contains
metadata and archive structure overhead.

### 65.6. OCI Index Inspection

The OCI index was inspected.

```bash
tar -xOf "$LAB_DIR/production-image.tar" index.json \
  | python3 -m json.tool
```

The observed index used:

```text
schemaVersion: 2
mediaType: application/vnd.oci.image.index.v1+json
```

The index referenced an image manifest with
the following digest:

```text
sha256:21c9cbdd877fdb290a1e7d9d5a662f458922a68c75ee80b77ae0c9c4725cff8e
```

The reported manifest descriptor size was:

```text
1007 bytes
```

The observed annotations included:

```text
io.containerd.image.name:
  docker.io/library/devops-go:production

org.opencontainers.image.ref.name:
  production
```

The referenced OCI manifest was not
separately extracted and inspected.

The index metadata was sufficient to
demonstrate the relationship between
image references and content descriptors.

### 65.7. OCI Object Relationships

```text
OCI Image Index
    |
    v
Image Manifest
    |
    +-- Image Configuration
    |
    +-- Filesystem Layer 1
    +-- Filesystem Layer 2
    +-- Filesystem Layer 3
    +-- Filesystem Layer 4
    +-- Filesystem Layer 5
```

The index and manifest are metadata objects.

The filesystem layers contain image
filesystem changes.

The configuration describes runtime
defaults and filesystem identity information.

Each content-addressed object can have
its own digest.

## 66. Image Configuration Analysis

### 66.1. Configuration Blob Extraction

The configuration blob was inspected
using the original image identifier.

```bash
tar -xOf "$LAB_DIR/production-image.tar" \
  "blobs/sha256/${ORIGINAL_IMAGE_ID#sha256:}" \
  | python3 -m json.tool
```

The Bash expression:

```bash
${ORIGINAL_IMAGE_ID#sha256:}
```

removes the matching sha256: prefix from
the beginning of the variable value.

For example:

```text
sha256:abcdef
```

becomes:

```text
abcdef
```

The resulting value matches the digest-based
filename stored in the archive.

This allowed the configuration blob to be
selected dynamically without manually
copying its complete filename.

### 66.2. Observed Platform Configuration

The image configuration reported:

```text
Operating system: linux
Architecture: amd64
```

The image represented the local
AMD64 production build.

### 66.3. Observed Runtime Configuration

The image configuration included:

```text
User: 10001:10001
WorkingDir: /app
ExposedPorts: 8080/tcp
Cmd: ["./server"]
ArgsEscaped: true
```

The image also contained the configured
PATH environment variable.

The inspected configuration preserved
the production Dockerfile runtime defaults.

### 66.4. Health Check Preservation

The configuration contained the health
check command:

```text
CMD-SHELL
wget -q --spider http://127.0.0.1:8080/ || exit 1
```

The timing configuration included:

```text
Interval: 10000000000
Timeout: 3000000000
StartPeriod: 5000000000
Retries: 3
```

The time values were represented in
nanoseconds.

These properties demonstrated that
docker save preserved image-level
health check configuration.

### 66.5. Image Creation Metadata

The configuration recorded the creation
timestamp:

```text
2026-12-02T09:13:12.958641909+01:00
```

This established that the local image
originated from an earlier Docker exercise.

It was not built from the latest Git
commit associated with the CI/CD lesson.

### 66.6. Image History

The configuration contained ten
history entries.

Five entries represented actual
filesystem layer changes.

Five entries were marked as empty
filesystem layers.

The metadata-only entries were
associated with instructions such as:

- Base image CMD.
- USER.
- EXPOSE.
- HEALTHCHECK.
- Final CMD.

Not every Dockerfile instruction creates
a new filesystem layer.

Some instructions modify image metadata
rather than filesystem content.

### 66.7. Root Filesystem Diff IDs

The configuration contained rootfs
diff_ids entries.

A Diff ID identifies the uncompressed
content of a filesystem layer.

The five Diff IDs corresponded to the
uncompressed filesystem layer identities
observed in the archive.

Compressed registry layer digests may
differ from uncompressed Diff IDs.

The digest comparison depends on which
representation of the content is being
identified.

### 66.8. Image Metadata Versus Runtime Flags

The archive preserved image-level
configuration.

It did not automatically preserve every
docker run option used in a previous
container execution.

Examples of runtime-only settings include:

- CPU limits.
- Memory limits.
- Swap configuration.
- Read-only root filesystem.
- Temporary filesystem mounts.
- Capability restrictions.
- Host port mappings.

A receiving deployment environment must
configure these runtime restrictions
separately.

## 67. SHA256 Archive Integrity Validation

### 67.1. Checksum Purpose

A checksum provides a way to detect
changes to file content.

The CI/CD artifact transfer mechanism
needed to verify that the downloaded
image archive matched the archive
produced by the CI runner.

SHA256 was selected for the integrity
comparison.

SHA256 produces a 256-bit digest,
normally represented using 64
hexadecimal characters.

### 67.2. Simulated Receiver Directory

A receiving directory was created.

```bash
mkdir -p "$LAB_DIR/receiver"
```

Command explanation:

- mkdir creates a directory.
- -p creates missing parent directories
  and accepts an already existing directory.
- receiver represents the destination
  of the simulated transfer.

The local exercise used two directories
on the same workstation.

It did not create a second independent
Docker engine.

### 67.3. Archive Transfer Simulation

The archive was copied.

```bash
cp \
  "$LAB_DIR/production-image.tar" \
  "$LAB_DIR/receiver/production-image.tar"
```

The cp command copies file content
from a source path to a destination path.

The operation represented the transfer
of an image archive between environments.

### 67.4. Source and Destination Checksums

Both archive files were inspected.

```bash
sha256sum \
  "$LAB_DIR/production-image.tar" \
  "$LAB_DIR/receiver/production-image.tar"
```

Both files returned the same checksum:

```text
bce77f11743437344d9eaec8772a11e296c9da4f21cda886008236428a7b0edc
```

This established that the copied file
matched the original archive content.

### 67.5. Checksum File Generation

A checksum file was generated.

```bash
(
  cd "$LAB_DIR" &&
  sha256sum production-image.tar > production-image.tar.sha256
)
```

Command explanation:

- Parentheses create a subshell.
- cd changes the subshell working directory.
- && executes the following command only if
  the directory change succeeds.
- sha256sum calculates the archive checksum.
- > writes the result into the checksum file.

The subshell prevents the directory change
from affecting the parent interactive shell.

The checksum file contains a relative
archive filename.

This makes the validation portable to
another directory containing the same files.

### 67.6. Checksum File Inspection

```bash
cat "$LAB_DIR/production-image.tar.sha256"
```

Observed content:

```text
bce77f11743437344d9eaec8772a11e296c9da4f21cda886008236428a7b0edc  production-image.tar
```

The checksum file contains:

- Expected SHA256 digest.
- Archive filename.

It does not contain the archive itself.

### 67.7. Checksum File Transfer

The checksum file was copied to the
receiving directory.

```bash
cp \
  "$LAB_DIR/production-image.tar.sha256" \
  "$LAB_DIR/receiver/"
```

The receiving directory now contained:

```text
production-image.tar
production-image.tar.sha256
```

The archive and its expected checksum
were available together.

### 67.8. Receiver-Side Checksum Validation

The checksum was validated.

```bash
(
  cd "$LAB_DIR/receiver" &&
  sha256sum --check production-image.tar.sha256
)

echo "Validation exit code: $?"
```

The --check option instructs sha256sum
to read the expected checksum and filename
from the supplied checksum file.

It calculates the checksum of the
referenced archive and compares the values.

Observed result:

```text
production-image.tar: OK
Validation exit code: 0
```

The copied archive successfully passed
the integrity validation.

### 67.9. Checksum Security Boundary

A matching SHA256 checksum establishes
that the inspected file matches the
expected digest.

It does not independently establish
who created the file.

If an attacker can replace both an
archive and its expected checksum,
the modified archive may still pass
checksum validation.

Artifact authenticity requires a
trusted source of the expected digest
or additional mechanisms such as
digital signatures and provenance
verification.

The lesson implemented archive
integrity validation.

It did not implement cryptographic
artifact signing.

A deliberately corrupted archive was
not separately tested.

## 68. Docker Image Loading and Identity Validation

### 68.1. Image Loading

The receiving archive was loaded.

```bash
docker load \
  --input "$LAB_DIR/receiver/production-image.tar"
```

Observed result:

```text
Loaded image: devops-go:production
```

The saved image reference was restored.

### 68.2. Loaded Image ID

The loaded image identifier was captured.

```bash
LOADED_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  devops-go:production)

echo "$ORIGINAL_IMAGE_ID"

echo "$LOADED_IMAGE_ID"
```

Both identifiers were:

```text
sha256:2784a6d293805211439605e2d663d5746ee81875eeb0123fa3fdd006fbd7172c
```

### 68.3. Image Identity Comparison

The local exercise compared the values.

```bash
if [ "$ORIGINAL_IMAGE_ID" = "$LOADED_IMAGE_ID" ]; then
  echo "Image identity validation passed"
else
  echo "Image identity validation failed"
fi
```

The equality comparison succeeded.

The local demonstration printed the
validation result.

It did not deliberately terminate
the interactive shell on failure.

The later GitHub Actions implementation
used an explicit non-zero exit status
for a failed comparison.

### 68.4. Local Exercise Limitation

The original image remained available
in the same local Docker engine.

Docker could therefore reuse existing
image content during the load operation.

The local exercise established archive
loading behavior and identifier equality.

It did not independently demonstrate
transfer into an empty Docker engine.

The later CI/CD implementation used
separate GitHub-hosted runners and
provided stronger practical evidence
of inter-runner artifact transfer.

## 69. Local Artifact Exercise Cleanup

### 69.1. Temporary File Inventory

Before removing temporary files, the
directory was inspected.

```bash
echo "$LAB_DIR"

find "$LAB_DIR" -type f

du -sh "$LAB_DIR"
```

Command explanation:

- find searches the selected directory tree.
- -type f restricts results to regular files.
- du estimates filesystem space usage.
- -s displays a summary.
- -h presents the size in human-readable units.

The directory contained four files:

```text
production-image.tar
production-image.tar.sha256
receiver/production-image.tar
receiver/production-image.tar.sha256
```

The reported total size was approximately:

```text
48M
```

### 69.2. Targeted File Removal

The temporary files were removed.

```bash
rm -- \
  "$LAB_DIR/receiver/production-image.tar" \
  "$LAB_DIR/receiver/production-image.tar.sha256" \
  "$LAB_DIR/production-image.tar" \
  "$LAB_DIR/production-image.tar.sha256"
```

The rm command removes the specified files.

The -- separator prevents subsequent
arguments from being interpreted as options.

Explicit filenames were used rather
than a broad recursive deletion.

This restricted the operation to the
known exercise files.

### 69.3. Directory Removal

The empty directories were removed.

```bash
rmdir -- "$LAB_DIR/receiver" "$LAB_DIR"
```

The rmdir command removes empty directories.

It fails when a selected directory
still contains files.

This provided an additional safeguard
against removing unexpected directory
content.

### 69.4. Cleanup Verification

```bash
if [ ! -e "$LAB_DIR" ]; then
  echo "Local lab cleanup successful"
else
  echo "Temporary lab directory still exists"
fi

docker image ls devops-go

docker ps -a

cd ~/workspace/azure-learning-labs

git status
```

The ! operator negates the filesystem
existence test.

The -e test checks whether the specified
path exists.

The observed result confirmed successful
temporary directory removal.

All eight existing devops-go images
were preserved.

The unrelated stopped hello-world
container was preserved.

The Git working tree remained clean.

## 70. Automated CI Image Export

### 70.1. Export Step Objective

The local artifact exercise established
the relevant Docker archive operations.

The same mechanism was then integrated
into the GitHub Actions CI pipeline.

The CI runner needed to generate:

- The validated production image archive.
- The expected archive checksum.
- The original Docker image identifier.

### 70.2. Environment Revalidation

Before implementing delivery, the
repository and registry were inspected.

```bash
git status

git log -3 --oneline

az acr show \
  --name acrdockercicdlab2026 \
  --resource-group rg-docker-cicd-lab \
  --query '{Name:name,LoginServer:loginServer,SKU:sku.name,ProvisioningState:provisioningState,AdminEnabled:adminUserEnabled}' \
  --output json
```

The repository was clean.

The registry remained available.

Its provisioning state was Succeeded.

The Basic SKU and disabled admin
account configuration were preserved.

### 70.3. Export Execution Condition

The export step used:

```yaml
if: github.event_name == 'push' && github.ref == 'refs/heads/main'
```

The condition restricted artifact
generation to eligible main branch
push events.

Pull request and manual CI executions
did not need to generate delivery
artifacts.

### 70.4. Runner Temporary Directory

The artifact directory was constructed
using:

```bash
ARTIFACT_DIR="$RUNNER_TEMP/docker-image-artifact"

mkdir -p "$ARTIFACT_DIR"
```

RUNNER_TEMP is a GitHub Actions
environment variable identifying
the runner's temporary directory.

The artifact files were stored outside
the repository working tree.

They were not committed to Git.

### 70.5. Automated Image Export

The validated image was exported.

```bash
docker save \
  --output "$ARTIFACT_DIR/production-image.tar" \
  "$FULL_IMAGE_NAME"
```

FULL_IMAGE_NAME identified the
Git SHA-versioned production image.

The archive therefore preserved the
reference required by the delivery job.

### 70.6. Original Image ID File

The original image identifier was
written to a text file.

```bash
docker image inspect \
  --format '{{.Id}}' \
  "$FULL_IMAGE_NAME" \
  > "$ARTIFACT_DIR/image-id.txt"
```

The redirection operator writes the
inspection result into the selected file.

The file becomes part of the artifact.

The receiving runner can use it to
compare the loaded image identifier
with the original CI image identifier.

### 70.7. Archive Checksum Generation

The archive checksum was generated
and immediately validated.

```bash
(
  cd "$ARTIFACT_DIR"

  sha256sum production-image.tar \
    > production-image.tar.sha256

  sha256sum --check production-image.tar.sha256
)
```

The checksum file used a relative
archive filename.

The immediate validation established
that the newly generated checksum
matched the exported archive.

The receiving runner would perform
the same validation after downloading
the artifact.

### 70.8. Artifact File Inventory

The artifact directory contained:

```text
production-image.tar
production-image.tar.sha256
image-id.txt
```

Each file served a separate purpose.

| File | Purpose |
|---|---|
| production-image.tar | Transfer the Docker image |
| production-image.tar.sha256 | Validate archive integrity |
| image-id.txt | Validate loaded image identity |

### 70.9. Export Diagnostics

The export step displayed relevant
artifact metadata.

Representative commands were:

```bash
cat "$ARTIFACT_DIR/image-id.txt"

cat "$ARTIFACT_DIR/production-image.tar.sha256"

ls -lh "$ARTIFACT_DIR"
```

These commands provided evidence of
artifact generation and its associated
integrity information.

## 71. GitHub Actions Artifact Upload

### 71.1. Artifact Storage

GitHub Actions artifacts provide a
mechanism for retaining files produced
during workflow execution.

The CI runner uploads the files to
GitHub's artifact storage.

Another job in the same workflow run
can download the named artifact.

The artifact is not a Git commit.

It is also different from a dependency
cache.

### 71.2. Artifact Versus Cache

| Property | Artifact | Cache |
|---|---|---|
| Main purpose | Preserve or transfer workflow output | Reduce repeated setup work |
| Example | Validated Docker image archive | Trivy executable or database |
| Used for delivery | Yes | Not in this implementation |
| Associated with workflow execution | Yes | Can be reused across eligible runs |
| Expected retention | Explicit artifact policy | Cache lifecycle policy |

The validated Docker image was treated
as a delivery artifact.

It was not stored in a dependency cache.

### 71.3. Initial Upload Action

The initial artifact upload used:

```yaml
uses: actions/upload-artifact@v4
```

The artifact configuration was
equivalent to:

```yaml
- name: Upload production Docker image artifact
  if: github.event_name == 'push' && github.ref == 'refs/heads/main'
  uses: actions/upload-artifact@v4
  with:
    name: production-docker-image
    path: ${{ runner.temp }}/docker-image-artifact/
    if-no-files-found: error
    retention-days: 1
    compression-level: 6
```

The action version was subsequently
updated.

### 71.4. Artifact Name

```yaml
name: production-docker-image
```

This identifies the artifact within
the workflow run.

The delivery job uses the same name
when downloading the artifact.

### 71.5. Artifact Path

```yaml
path: ${{ runner.temp }}/docker-image-artifact/
```

The runner.temp expression identifies
the runner temporary directory.

The configured path selects the
directory containing the three
delivery artifact files.

The expression is evaluated by
GitHub Actions.

It is not a Bash variable expression.

### 71.6. Missing File Handling

```yaml
if-no-files-found: error
```

This causes the upload action to fail
when no files match the configured path.

It does not independently establish
that all three expected files are present.

The delivery job therefore performs
explicit checks for every required file.

### 71.7. Artifact Retention

```yaml
retention-days: 1
```

The artifact was configured for
one day of retention.

The intended delivery operation
occurs within the same workflow run.

Long-term storage of the image
archive was not required.

The final published image was intended
to reside in Azure Container Registry.

An expired artifact may prevent a
later delivery-only rerun from succeeding.

### 71.8. Compression Level

```yaml
compression-level: 6
```

The artifact upload action compresses
the selected files into its artifact
archive format.

Compression can reduce transfer size.

Higher compression levels may require
additional CPU time.

The selected value provided the
configured intermediate compression
level.

No separate compression benchmark
was performed.

### 71.9. Export and Upload Commit

The export and upload stages were
introduced in:

```text
3549262 ci(docker): export and upload versioned image artifact
```

The commit added 51 lines to the workflow.

The changes were pushed to main.

## 72. First Automated Artifact Upload Results

### 72.1. Workflow Execution

The first automated export and upload
were validated during workflow run 9.

The complete workflow execution
completed successfully in approximately:

```text
1 minute 13 seconds
```

### 72.2. Versioned Image

The exported image reference was:

```text
acrdockercicdlab2026.azurecr.io/devops-go:3549262b02955449bbc6b50cf8e2bdd1d04368a5
```

The original image ID was:

```text
sha256:2882f1c6108622bb739e6bd6bd2f644a3180aaf9180b04d3c73a9a4777d73f84
```

### 72.3. Archive Checksum

The generated TAR archive checksum was:

```text
d07a26ea90c8a9369f3134d3e2361ed9616a2f9252a91e59b51deff0d3ef82c2
```

The immediate validation reported:

```text
production-image.tar: OK
```

### 72.4. Generated Artifact Files

The reported artifact directory contained:

| File | Reported size |
|---|---:|
| production-image.tar | Approximately 12M |
| production-image.tar.sha256 | 87 bytes |
| image-id.txt | 72 bytes |

The image ID file contained the
sha256: prefix, the hexadecimal digest
and a terminating newline.

The checksum file contained the
digest, separator characters, filename
and terminating newline.

### 72.5. Artifact Upload Result

The upload action identified three
files for uploading.

The reported common ancestor was:

```text
/home/runner/work/_temp/docker-image-artifact
```

The final uploaded artifact size was:

```text
12033131 bytes
```

The artifact ID was:

```text
17546855847
```

The uploaded artifact digest was:

```text
0dfc948f2bb4351d3ac7725d64bcfa17e7bbe1d12017fe165e9376845f840ee4
```

### 72.6. Artifact Digest Versus TAR Checksum

The artifact digest described the
uploaded artifact archive.

The TAR checksum described the
production-image.tar file contained
inside that artifact.

The values were different because
they identified different byte content.

Both integrity mechanisms were
retained.

### 72.7. Upload Action Warnings

The initial upload execution displayed
Node.js-related deprecation warnings.

The warnings included references
to deprecated Node.js APIs.

The artifact upload itself succeeded.

The action versions were subsequently
updated during delivery implementation.

The warnings were not treated as
evidence of an unsuccessful upload.

## 73. Continuous Delivery Job Implementation

### 73.1. Delivery Job Objective

The delivery job needed to:

1. Wait for successful CI completion.
2. Download the production image artifact.
3. Validate required artifact files.
4. Validate the TAR checksum.
5. Load the production Docker image.
6. Compare the loaded image ID.
7. Authenticate to Azure using OIDC.
8. Authenticate to Azure Container Registry.
9. Publish the validated image.

The delivery job did not rebuild the
application.

### 73.2. Delivery Job Dependency

```yaml
cd:
  name: Continuous Delivery
  needs: ci
  if: github.event_name == 'push' && github.ref == 'refs/heads/main'
  runs-on: ubuntu-latest
```

The needs property creates the
dependency on successful CI completion.

The event condition restricts the
delivery job to eligible main branch
push events.

The runner is independent of the
CI runner.

### 73.3. Delivery Permissions

```yaml
permissions:
  contents: read
  id-token: write
```

The delivery job receives OIDC token
request permission.

The CI job does not receive this
additional permission.

Azure authentication occurs only
after artifact validation.

### 73.4. Artifact Download

The initial delivery implementation
used:

```yaml
- name: Download production Docker image artifact
  uses: actions/download-artifact@v5
  with:
    name: production-docker-image
    path: ${{ runner.temp }}/docker-image-artifact/
```

The action retrieves the artifact
associated with the workflow run.

The artifact name matches the
CI upload configuration.

The destination directory is local
to the delivery runner.

### 73.5. No Repository Checkout in CD

The delivery job did not require a
separate repository checkout.

The delivery operation used:

- The downloaded Docker image.
- GitHub Actions execution metadata.
- Repository authentication variables.
- Azure CLI and Docker.

Application source code was not
required for rebuilding because
no rebuild was performed.

## 74. Automated Artifact Integrity Validation

### 74.1. Required File Checks

The delivery job checked the
expected artifact files.

The implemented logic was equivalent to:

```bash
ARTIFACT_DIR="$RUNNER_TEMP/docker-image-artifact"

cd "$ARTIFACT_DIR"

test -s production-image.tar

test -s production-image.tar.sha256

test -s image-id.txt
```

The test command evaluates a condition.

The -s option checks that the specified
file exists and has a size greater
than zero.

A missing or empty required file
causes the relevant command to
return an unsuccessful status.

The GitHub Actions shell failure
handling prevents the step from
continuing normally after such a failure.

### 74.2. Archive Checksum Validation

```bash
sha256sum --check production-image.tar.sha256
```

The delivery runner calculates the
checksum of the downloaded archive.

The calculated value is compared
with the expected value generated
by the CI runner.

The archive must pass this validation
before the image is loaded.

### 74.3. Integrity Validation Failure

A missing artifact, empty required
file or unsuccessful checksum comparison
prevents the ordinary subsequent
delivery steps from executing.

The delivery job does not intentionally
continue to Azure authentication after
an unsuccessful validation.

These failure conditions were
implemented but were not deliberately
triggered in a separate corrupted
artifact test.

## 75. Automated Docker Image Loading

### 75.1. Image Reference Reconstruction

The delivery runner reconstructed the
expected image reference.

```bash
FULL_IMAGE_NAME="acrdockercicdlab2026.azurecr.io/devops-go:${GITHUB_SHA}"
```

The CI and CD jobs belong to the
same workflow execution.

The GITHUB_SHA value identifies the
same event-associated source revision.

The expected image reference therefore
matches the reference created during CI.

### 75.2. Archive Loading

```bash
docker load \
  --input "$ARTIFACT_DIR/production-image.tar"
```

The command loads the archived image
into the delivery runner's Docker engine.

The production application is not
compiled again.

The Dockerfile is not executed again.

### 75.3. Original Image ID Retrieval

```bash
ORIGINAL_IMAGE_ID=$(cat "$ARTIFACT_DIR/image-id.txt")
```

The cat command reads the expected
image identifier from the artifact file.

Command substitution assigns the
value to the shell variable.

The expected identifier originates
from the CI runner.

### 75.4. Loaded Image ID Retrieval

```bash
LOADED_IMAGE_ID=$(docker image inspect \
  --format '{{.Id}}' \
  "$FULL_IMAGE_NAME")
```

The delivery runner inspects the
loaded image.

The resulting identifier describes
the image now available in the
receiving Docker engine.

### 75.5. Mandatory Image Identity Comparison

```bash
echo "Original image ID: $ORIGINAL_IMAGE_ID"

echo "Loaded image ID: $LOADED_IMAGE_ID"

if [ "$ORIGINAL_IMAGE_ID" != "$LOADED_IMAGE_ID" ]; then
  echo "Image identity validation failed"
  exit 1
fi

echo "Image identity validation passed"
```

The comparison prevents the ordinary
delivery process from continuing
when the loaded image identifier
does not match the expected value.

The validation complements the
archive checksum comparison.

The checksum validates archive bytes.

The image ID comparison validates
the expected loaded image configuration
identity.

## 76. First Inter-Runner Transfer Validation

### 76.1. Transfer Implementation Commit

The delivery artifact transfer and
image validation implementation was
committed as:

```text
87ec6dc ci(docker): implement CD artifact transfer and image validation
```

The commit contained:

```text
58 insertions
1 deletion
```

It introduced the delivery job
and updated the upload action from
version 4 to version 5.

### 76.2. Successful Delivery Execution

The delivery job completed in
approximately seven seconds.

At this stage, it downloaded,
validated and loaded the image.

Azure registry publishing had not
yet been added to the job.

### 76.3. Downloaded Artifact

The observed artifact ID was:

```text
17703493396
```

The reported artifact size was:

```text
12035409 bytes
```

The expected and calculated artifact
archive digests matched:

```text
5c854c429af6bd94bf7225386cad15a19280070b40b4b80d1e2118e5bb5de03c
```

### 76.4. TAR Integrity Result

The internal Docker archive checksum
validation reported success.

The delivery runner then loaded the
versioned production image.

### 76.5. Loaded Image Reference

```text
acrdockercicdlab2026.azurecr.io/devops-go:87ec6dce028f4d838df16131e2452fb0f3dc4686
```

### 76.6. Image Identity Result

Both the original and loaded image
identifiers were:

```text
sha256:c283f4b07ea6c3535962ae34b3d54dfd37d1d3be1e1e0d8b41c181bba1cabd75
```

The comparison passed.

This demonstrated successful transfer
of the validated image between
independent GitHub-hosted runners.

The delivery job did not rebuild
the image.

## 77. Artifact Action Version Updates

### 77.1. Node.js Runtime Warnings

The artifact download action version 5
displayed a Node.js 20 deprecation
warning.

The logs also contained deprecated
API warnings.

The transfer operation itself
completed successfully.

The action versions were updated
before completing automated registry
publishing.

### 77.2. Action Version Replacement

The workflow was modified using:

```bash
sed -i \
  -e 's|actions/upload-artifact@v5|actions/upload-artifact@v6|' \
  -e 's|actions/download-artifact@v5|actions/download-artifact@v7|' \
  .github/workflows/docker-ci-cd.yml
```

Command explanation:

- sed performs text substitution.
- -i modifies the target file in place.
- Each -e argument supplies a separate
  substitution expression.
- The pipe character is used as the
  substitution delimiter.

The final selected action versions were:

```text
actions/upload-artifact@v6
actions/download-artifact@v7
```

### 77.3. Action Reference Verification

```bash
grep -nE 'actions/(upload|download)-artifact@' \
  .github/workflows/docker-ci-cd.yml

git diff --check
```

The regular expression selects both
artifact action references.

The -n option displays line numbers.

The -E option enables extended
regular expression syntax.

The verification confirmed that the
intended references had been updated.

### 77.4. Action Update Validation Boundary

The final delivery logs confirmed
successful execution using download
action version 7.

The previous Node.js 20 deprecation
warning was not present in the
supplied final CD log.

A Buffer-related deprecation warning
remained visible.

The warning did not prevent successful
artifact transfer or publishing.

The final CI upload log was not
separately inspected for every
possible runtime warning.

## 78. Automated Azure Authentication

### 78.1. Authentication Placement

Azure authentication was added after
artifact checksum and image identity
validation.

This avoided requesting Azure access
for an artifact that had already
failed a required delivery validation.

### 78.2. Azure Login Action

The delivery job used:

```yaml
- name: Login to Azure using OIDC
  uses: azure/login@v3.1.0
  with:
    client-id: ${{ vars.ACR_AZURE_CLIENT_ID }}
    tenant-id: ${{ vars.ACR_AZURE_TENANT_ID }}
    subscription-id: ${{ vars.ACR_AZURE_SUBSCRIPTION_ID }}
```

The configuration reused the dedicated
Docker OIDC identity validated earlier
in the lesson.

No long-lived Azure client secret
was required.

### 78.3. Federated Authentication

The Azure login action requested
a GitHub OIDC token.

Microsoft Entra ID validated the
token against the Docker application's
Federated Credential.

The resulting Azure authentication
context was associated with the
Docker Service Principal.

The Service Principal possessed
the registry-scoped AcrPush role.

### 78.4. Authentication Versus Registry Login

Successful Azure authentication
establishes an Azure CLI context.

Docker registry operations require
the appropriate registry authentication
context.

The next step therefore executed
az acr login.

## 79. Automated Azure Container Registry Publishing

### 79.1. Registry Authentication

```yaml
- name: Login to Azure Container Registry
  run: |
    az acr login --name acrdockercicdlab2026
```

The command uses the authenticated
Azure CLI context to establish
registry authentication for Docker.

The selected registry name is
different from its complete
login server hostname.

### 79.2. Publishing Step

The publishing logic was equivalent to:

```yaml
- name: Publish production Docker image
  run: |
    FULL_IMAGE_NAME="acrdockercicdlab2026.azurecr.io/devops-go:${GITHUB_SHA}"

    echo "Publishing image: $FULL_IMAGE_NAME"

    docker push "$FULL_IMAGE_NAME"

    echo "Image published successfully"
```

The docker push command uploads
the referenced image content to
the remote registry.

The fully qualified image reference
identifies the destination registry,
repository and version tag.

### 79.3. Registry Content Upload

During docker push, Docker communicates
with the registry to upload required
image content.

The operation can include:

- Checking whether blobs already exist.
- Uploading missing filesystem layer blobs.
- Uploading image configuration content.
- Publishing manifest information.
- Associating the selected tag with
  the resulting manifest.

Existing registry blobs may be reused.

A push log entry does not necessarily
represent a separate filesystem layer
for every uploaded object.

### 79.4. Delivery Implementation Commit

The completed automated publishing
implementation was committed as:

```text
a8a076d ci(docker): implement automated ACR publishing using OIDC
```

The workflow change contained:

```text
24 insertions
2 deletions
```

The change introduced the final
Azure authentication and publishing
steps together with the artifact
action version updates.

The commit was pushed to main.

## 80. Successful Automated Delivery Results

### 80.1. Delivery Job Duration

The completed Continuous Delivery
job succeeded in approximately:

```text
30 seconds
```

Observed operations included:

| Operation | Approximate duration |
|---|---:|
| Runner setup | 2 seconds |
| Artifact download | 3 seconds |
| Artifact validation | 1 second |
| Image loading and identity validation | 1 second |
| Azure OIDC authentication | 8 seconds |
| ACR login | 5 seconds |
| Docker image push | 5 seconds |
| Azure post-job cleanup | 1 second |

The complete job duration also
included other execution overhead.

### 80.2. Observed Action Revisions

The final delivery logs reported
download-artifact version 7 with
the resolved action revision:

```text
37930b1c2abaa49bbe596cd826c3c89aef350131
```

The Azure login action version 3.1.0
resolved to:

```text
a641126d1b8aa4d1fa005f4f92df94a3a4c4c906
```

These revisions describe the
observed execution.

The workflow itself continued to
reference version tags.

### 80.3. Downloaded Artifact Metadata

The final downloaded artifact ID was:

```text
17705446177
```

Its reported size was:

```text
12036023 bytes
```

The expected and calculated artifact
archive digests matched:

```text
cb33764374b3dd5947d61b703a7ff5fcb1805039a3ce6adc5a65de00a08794f9
```

The internal TAR checksum validation
also succeeded.

### 80.4. Final Versioned Image Reference

The image loaded by the delivery
runner was:

```text
acrdockercicdlab2026.azurecr.io/devops-go:a8a076d680169162ea42ec82cc5957068ece4231
```

### 80.5. Final Image Identity Validation

The original and loaded image IDs
were reported as:

```text
sha256:0039772d5f7329976fd0c6dbd639a3027b8ad3d70cbe3af4341e010d4d7cee80
```

The values matched.

The delivery job therefore continued
to Azure authentication.

### 80.6. Successful OIDC Authentication

The authentication logs reported:

```text
Issuer:
https://token.actions.githubusercontent.com

Subject:
repo:Tomislav89@15340421/azure-learning-labs@1325714503:ref:refs/heads/main

Audience:
api://AzureADTokenExchange
```

The observed workflow reference was:

```text
Tomislav89/azure-learning-labs/.github/workflows/docker-ci-cd.yml@refs/heads/main
```

The issuer, subject and audience
matched the configured Federated
Credential.

The Azure subscription context was
successfully established.

### 80.7. Successful Registry Login

The registry authentication step
reported:

```text
Login Succeeded
```

The Docker client was ready to
perform the authorized registry
publishing operation.

### 80.8. Successful Docker Push

The Docker push operation reported
successful upload of the following
content identifiers:

```text
fe490feb0f49
187394ef18a1
36eed33f4ce0
466eb83e5385
881fc932939e
c0d3c0ef6ca1
```

The final push output reported
the versioned tag and digest:

```text
sha256:0039772d5f7329976fd0c6dbd639a3027b8ad3d70cbe3af4341e010d4d7cee80
```

The reported manifest-related size
was 856 bytes.

This was not the total application
image size.

The push operation completed
successfully.

### 80.9. Digest Interpretation

The supplied final execution logs
reported the same digest value for
the inspected image ID and the
registry push result.

The subsequent ACR inspection also
reported that digest.

This observed equality is recorded
as historical execution evidence.

It must not be generalized into
a rule that Docker image configuration
IDs and registry manifest digests
are always identical.

The raw registry manifest and its
configuration descriptor were not
separately retrieved during this
final publishing validation.

### 80.10. Post-Job Azure Cleanup

The Azure login action executed
its post-job cleanup.

The observed operation included:

```bash
az account clear
```

The runner also performed process
cleanup.

An orphan Python process was
terminated during runner cleanup.

The delivery runner was an ephemeral
GitHub-hosted execution environment.

No permanent local Azure login
session was introduced on the
developer workstation.

## 81. Azure Container Registry Verification

### 81.1. Repository Inventory

The registry repository inventory
was inspected locally.

```bash
az acr repository list \
  --name acrdockercicdlab2026 \
  --output table
```

Observed repository:

```text
devops-go
```

The expected application repository
was present.

### 81.2. Registry Tag Inspection

The repository tags were inspected.

```bash
az acr repository show-tags \
  --name acrdockercicdlab2026 \
  --repository devops-go \
  --detail \
  --output table
```

Command explanation:

- az acr repository show-tags retrieves
  tags associated with a repository.
- --name selects the registry.
- --repository selects the image repository.
- --detail requests additional tag metadata.
- --output table presents the result.

The registry contained one versioned
image tag:

```text
a8a076d680169162ea42ec82cc5957068ece4231
```

The observed registry digest was:

```text
sha256:0039772d5f7329976fd0c6dbd639a3027b8ad3d70cbe3af4341e010d4d7cee80
```

### 81.3. Registry Creation Timestamp

The image tag metadata reported:

```text
CreatedTime:
2026-12-23T20:45:04.3982287Z

LastUpdateTime:
2026-12-23T20:45:04.3982287Z
```

The UTC timestamp corresponded
to approximately 21:45 local
Central European Time.

The creation and update timestamps
were identical in the observed result.

### 81.4. Specific Image Inspection

The current Git commit SHA was
captured.

```bash
GIT_SHA=$(git rev-parse HEAD)
```

The corresponding registry image
was inspected.

```bash
az acr repository show \
  --name acrdockercicdlab2026 \
  --image "devops-go:${GIT_SHA}" \
  --output json
```

The result confirmed the expected:

- Repository name.
- Versioned image tag.
- Registry digest.
- Creation timestamp.
- Last update timestamp.

### 81.5. Registry Image Attributes

The returned changeable attributes
included enabled values for:

```text
deleteEnabled
listEnabled
readEnabled
writeEnabled
```

The image reference was not protected
by an enforced immutable tag policy.

The signed property was reported
as false.

No image signing mechanism was
implemented during this lesson.

### 81.6. Publishing Validation Result

The registry inspection provided
independent confirmation that the
image published by GitHub Actions
was present in Azure Container Registry.

The complete pipeline had successfully:

- Tested the application.
- Built the production image.
- Inspected the image.
- Executed the smoke test.
- Passed the security gate.
- Assigned the Git SHA image tag.
- Exported the validated image.
- Uploaded the artifact.
- Downloaded the artifact.
- Validated archive integrity.
- Loaded the image.
- Validated image identity.
- Authenticated to Azure.
- Authenticated to ACR.
- Published the image.

## 82. Artifact Transfer and Publishing Summary

### 82.1. Implementation History

| Commit | Implementation |
|---|---|
| 3549262 | Export and upload the versioned image artifact |
| 87ec6dc | Implement CD artifact transfer and image validation |
| a8a076d | Implement automated ACR publishing using OIDC |

### 82.2. Completed Practical Activities

- [x] Inspect local Docker image inventory.
- [x] Create a temporary artifact exercise directory.
- [x] Export a Docker image using docker save.
- [x] Inspect the TAR archive format.
- [x] Inspect Docker manifest metadata.
- [x] Inspect OCI index metadata.
- [x] Inspect image configuration metadata.
- [x] Understand filesystem layers and Diff IDs.
- [x] Generate a SHA256 archive checksum.
- [x] Simulate artifact transfer.
- [x] Validate the copied archive.
- [x] Load the Docker image.
- [x] Compare original and loaded image IDs.
- [x] Remove temporary local exercise files.
- [x] Implement automated CI image export.
- [x] Implement GitHub artifact upload.
- [x] Implement independent CD artifact download.
- [x] Validate required artifact files.
- [x] Validate archive integrity.
- [x] Validate loaded image identity.
- [x] Update artifact action versions.
- [x] Authenticate to Azure using OIDC.
- [x] Authenticate to Azure Container Registry.
- [x] Publish the validated production image.
- [x] Verify the published registry image.

### 82.3. Implementation Limitations

The artifact transfer mechanism did
not implement:

- Artifact digital signatures.
- Independent provenance verification.
- Immutable registry tags.
- Multi-platform production images.
- Long-term GitHub artifact retention.
- A deliberately corrupted artifact test.
- Automatic deployment to a running
  application environment.

The fixed artifact name also introduces
potential considerations for rerunning
an existing workflow execution.

A full rerun may encounter an existing
artifact with the same name, depending
on action behavior and artifact state.

A delivery-only rerun requires the
original artifact to remain available.

These rerun scenarios were not
separately tested.

### 82.4. Final Delivery Architecture

```mermaid
flowchart TD
    A[CI validated image] --> B[Git SHA tag]
    B --> C[Docker save]
    C --> D[TAR checksum and image ID]
    D --> E[Upload artifact]
    E --> F[Download artifact in CD]
    F --> G[Validate required files]
    G --> H[Validate TAR checksum]
    H --> I[Docker load]
    I --> J[Compare image IDs]
    J --> K[Azure OIDC login]
    K --> L[ACR login]
    L --> M[Docker push]
    M --> N[Versioned image in ACR]
```

The implementation successfully
demonstrated build-once container
delivery between independent
GitHub Actions runners.


## 83. Complete Implementation Reference

### 83.1. Authoritative Configuration

The previous documentation sections explained
the implementation incrementally.

Some earlier code listings represented the
implemented behavior rather than reproducing
every original line and output message.

This section contains the actual configuration
and application source files retrieved directly
from the completed local Git repository.

The files represent the implementation
available at the end of the practical lesson.

The Docker CI/CD workflow was completed in:

```text
a8a076d ci(docker): implement automated ACR publishing using OIDC
```

The temporary Azure resources required by
these workflows were subsequently removed.

The workflows were retained for educational
reference and future reuse.

### 83.2. Relevant Repository Structure

```text
azure-learning-labs/
|
+-- .github/
|   |
|   +-- workflows/
|       |
|       +-- docker-ci-cd.yml
|       +-- docker-oidc-test.yml
|       +-- existing Azure and Terraform workflows
|
+-- docker/
    |
    +-- README.md
    |
    +-- multistage-lab/
        |
        +-- .dockerignore
        +-- Dockerfile.production
        +-- main.go
        +-- main_test.go
        +-- go.mod
        +-- other Dockerfile variants
        +-- compose.production.yaml
```

The diagram focuses on the files relevant
to this lesson.

It is not an exhaustive listing of the
complete repository.

### 83.3. Complete Docker CI/CD Workflow

Source file:

```text
.github/workflows/docker-ci-cd.yml
```

The following listing was retrieved directly
from the completed workflow file.


```yaml
name: Docker CI/CD Pipeline

on:
  workflow_dispatch:

  push:
    branches:
      - main
    paths:
      - 'docker/multistage-lab/**'
      - '.github/workflows/docker-ci-cd.yml'

  pull_request:
    branches:
      - main
    paths:
      - 'docker/multistage-lab/**'
      - '.github/workflows/docker-ci-cd.yml'

permissions:
  contents: read

jobs:
  ci:
    name: Continuous Integration
    runs-on: ubuntu-latest

    steps:
      - name: Checkout source code
        uses: actions/checkout@v6

      - name: Run Go unit tests
        run: |
          docker run --rm \
            --mount "type=bind,source=${GITHUB_WORKSPACE}/docker/multistage-lab,target=/app,readonly" \
            --workdir /app \
            golang:1.27.5-alpine \
            go test -v -count=1 ./...

      - name: Build production Docker image
        run: |
          docker build \
            --pull \
            --file docker/multistage-lab/Dockerfile.production \
            --tag devops-go:ci \
            docker/multistage-lab

      - name: Inspect production Docker image
        run: |
          docker image ls devops-go:ci

          docker image inspect devops-go:ci \
            --format 'Image ID: {{.Id}}
          OS: {{.Os}}
          Architecture: {{.Architecture}}
          Size in bytes: {{.Size}}
          User: {{.Config.User}}
          Entrypoint: {{json (index .Config "Entrypoint")}}
          Command: {{json .Config.Cmd}}
          Healthcheck: {{json .Config.Healthcheck}}'

      - name: Smoke test production container
        shell: bash
        run: |
          CONTAINER_NAME="devops-go-ci-test"

          trap 'docker logs "$CONTAINER_NAME" || true; docker rm -f "$CONTAINER_NAME" || true' EXIT

          docker run -d \
            --name "$CONTAINER_NAME" \
            --cpus=0.5 \
            --memory=128m \
            --memory-swap=128m \
            --read-only \
            --tmpfs /tmp:rw,noexec,nosuid,size=16m \
            --cap-drop=ALL \
            --security-opt=no-new-privileges:true \
            -p 127.0.0.1:8080:8080 \
            devops-go:ci

          for attempt in $(seq 1 15); do
            HEALTH=$(docker inspect \
              --format '{{.State.Health.Status}}' \
              "$CONTAINER_NAME")

            echo "Healthcheck attempt $attempt: $HEALTH"

            if [ "$HEALTH" = "healthy" ]; then
              break
            fi

            sleep 2
          done

          if [ "$HEALTH" != "healthy" ]; then
            echo "Container failed to become healthy"
            exit 1
          fi

          RESPONSE=$(curl --fail --silent --show-error \
            --max-time 5 http://127.0.0.1:8080/)

          EXPECTED="Hello from Docker Multi-stage Build Lab!"

          echo "Expected response: $EXPECTED"
          echo "Actual response: $RESPONSE"

          if [ "$RESPONSE" != "$EXPECTED" ]; then
            echo "Smoke test failed"
            exit 1
          fi

          echo "Smoke test passed"

      - name: Run Trivy security scan
        uses: aquasecurity/trivy-action@v0.36.0
        with:
          version: 'v0.77.0'
          scan-type: 'image'
          image-ref: 'devops-go:ci'
          scanners: 'vuln'
          format: 'table'
          severity: 'HIGH,CRITICAL'
          vuln-type: 'os,library'
          ignore-unfixed: false
          exit-code: '1'
        env:
          TRIVY_IMAGE_SRC: docker

      - name: Version production Docker image
        shell: bash
        run: |
          IMAGE_NAME="devops-go"
          IMAGE_TAG="$GITHUB_SHA"
          ACR_LOGIN_SERVER="acrdockercicdlab2026.azurecr.io"

          FULL_IMAGE_NAME="${ACR_LOGIN_SERVER}/${IMAGE_NAME}:${IMAGE_TAG}"

          echo "Git commit SHA: $GITHUB_SHA"
          echo "Source image: ${IMAGE_NAME}:ci"
          echo "Versioned image: $FULL_IMAGE_NAME"

          docker tag "${IMAGE_NAME}:ci" "$FULL_IMAGE_NAME"

          docker image ls "$ACR_LOGIN_SERVER/$IMAGE_NAME"

          SOURCE_IMAGE_ID=$(docker image inspect \
            --format '{{.Id}}' "${IMAGE_NAME}:ci")

          VERSIONED_IMAGE_ID=$(docker image inspect \
            --format '{{.Id}}' "$FULL_IMAGE_NAME")

          echo "Source image ID: $SOURCE_IMAGE_ID"
          echo "Versioned image ID: $VERSIONED_IMAGE_ID"

          if [ "$SOURCE_IMAGE_ID" != "$VERSIONED_IMAGE_ID" ]; then
            echo "Image identity validation failed"
            exit 1
          fi

          echo "Image identity validation passed"

      - name: Export production Docker image
        shell: bash
        if: github.event_name == 'push' && github.ref == 'refs/heads/main'
        run: |
          IMAGE_NAME="devops-go"
          IMAGE_TAG="$GITHUB_SHA"
          ACR_LOGIN_SERVER="acrdockercicdlab2026.azurecr.io"

          FULL_IMAGE_NAME="${ACR_LOGIN_SERVER}/${IMAGE_NAME}:${IMAGE_TAG}"

          ARTIFACT_DIR="$RUNNER_TEMP/docker-image-artifact"

          mkdir -p "$ARTIFACT_DIR"

          docker save \
            --output "$ARTIFACT_DIR/production-image.tar" \
            "$FULL_IMAGE_NAME"

          docker image inspect \
            --format '{{.Id}}' "$FULL_IMAGE_NAME" \
            > "$ARTIFACT_DIR/image-id.txt"

          (
            cd "$ARTIFACT_DIR"
            sha256sum production-image.tar > production-image.tar.sha256
            sha256sum --check production-image.tar.sha256
          )

          echo "Exported image: $FULL_IMAGE_NAME"
          echo "Original image ID:"
          cat "$ARTIFACT_DIR/image-id.txt"

          echo "Archive checksum:"
          cat "$ARTIFACT_DIR/production-image.tar.sha256"

          echo "Artifact directory contents:"
          ls -lh "$ARTIFACT_DIR"

      - name: Upload production Docker image artifact
        if: github.event_name == 'push' && github.ref == 'refs/heads/main'
        uses: actions/upload-artifact@v6
        with:
          name: production-docker-image
          path: |
            ${{ runner.temp }}/docker-image-artifact/production-image.tar
            ${{ runner.temp }}/docker-image-artifact/production-image.tar.sha256
            ${{ runner.temp }}/docker-image-artifact/image-id.txt
          if-no-files-found: error
          retention-days: 1
          compression-level: 6

  cd:
    name: Continuous Delivery
    needs: ci
    if: github.event_name == 'push' && github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest

    permissions:
      contents: read
      id-token: write

    steps:
      - name: Download production Docker image artifact
        uses: actions/download-artifact@v7
        with:
          name: production-docker-image
          path: ${{ runner.temp }}/docker-image-artifact

      - name: Validate downloaded Docker image artifact
        shell: bash
        run: |
          ARTIFACT_DIR="$RUNNER_TEMP/docker-image-artifact"

          cd "$ARTIFACT_DIR"

          test -s production-image.tar
          test -s production-image.tar.sha256
          test -s image-id.txt

          sha256sum --check production-image.tar.sha256

          echo "Artifact integrity validation passed"

      - name: Load and validate production Docker image
        shell: bash
        run: |
          ARTIFACT_DIR="$RUNNER_TEMP/docker-image-artifact"

          FULL_IMAGE_NAME="acrdockercicdlab2026.azurecr.io/devops-go:${GITHUB_SHA}"

          docker load \
            --input "$ARTIFACT_DIR/production-image.tar"

          ORIGINAL_IMAGE_ID=$(cat "$ARTIFACT_DIR/image-id.txt")

          LOADED_IMAGE_ID=$(docker image inspect \
            --format '{{.Id}}' "$FULL_IMAGE_NAME")

          echo "Original image ID: $ORIGINAL_IMAGE_ID"
          echo "Loaded image ID:   $LOADED_IMAGE_ID"

          if [ "$ORIGINAL_IMAGE_ID" != "$LOADED_IMAGE_ID" ]; then
            echo "Image identity validation failed"
            exit 1
          fi

          echo "Image identity validation passed"

      - name: Login to Azure using OIDC
        uses: azure/login@v3.1.0
        with:
          client-id: ${{ vars.ACR_AZURE_CLIENT_ID }}
          tenant-id: ${{ vars.ACR_AZURE_TENANT_ID }}
          subscription-id: ${{ vars.ACR_AZURE_SUBSCRIPTION_ID }}

      - name: Login to Azure Container Registry
        run: |
          az acr login --name acrdockercicdlab2026

      - name: Publish production Docker image
        shell: bash
        run: |
          FULL_IMAGE_NAME="acrdockercicdlab2026.azurecr.io/devops-go:${GITHUB_SHA}"

          echo "Publishing image: $FULL_IMAGE_NAME"

          docker push "$FULL_IMAGE_NAME"

          echo "Docker image published successfully"

```

### 83.4. Complete Docker OIDC Test Workflow

Source file:

```text
.github/workflows/docker-oidc-test.yml
```

This workflow isolates Azure and ACR
authentication from application delivery.


```yaml
name: Docker ACR OIDC Login Test

on:
  workflow_dispatch:

permissions:
  contents: read
  id-token: write

jobs:
  acr-login-test:
    runs-on: ubuntu-latest

    steps:
      - name: Login to Azure using OIDC
        uses: azure/login@v3.1.0
        with:
          client-id: ${{ vars.ACR_AZURE_CLIENT_ID }}
          tenant-id: ${{ vars.ACR_AZURE_TENANT_ID }}
          subscription-id: ${{ vars.ACR_AZURE_SUBSCRIPTION_ID }}

      - name: Verify Azure identity
        run: |
          az account show \
            --query "{Subscription:name,Identity:user.name,IdentityType:user.type}" \
            --output json

      - name: Login to Azure Container Registry
        run: |
          az acr login --name acrdockercicdlab2026

```

### 83.5. Complete Production Dockerfile

Source file:

```text
docker/multistage-lab/Dockerfile.production
```

This is the production build definition
used by the completed CI pipeline.


```dockerfile
# Stage 1 - Build the application
FROM golang:1.27.5-alpine AS builder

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

### 83.6. Complete Go Application Source

Source file:

```text
docker/multistage-lab/main.go
```


```go
package main

import (
    "fmt"
    "log"
    "net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello from Docker Multi-stage Build Lab!")
}

func main() {
    http.HandleFunc("/", helloHandler)

    log.Println("Server listening on port 8080")

    log.Fatal(http.ListenAndServe(":8080", nil))
}

```

### 83.7. Complete Go Unit Test

Source file:

```text
docker/multistage-lab/main_test.go
```


```go
package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHelloHandler(t *testing.T) {
    request := httptest.NewRequest(http.MethodGet, "/", nil)
    response := httptest.NewRecorder()

    helloHandler(response, request)

    if response.Code != http.StatusOK {
        t.Errorf("Expected status %d, got %d",
            http.StatusOK, response.Code)
    }

    expected := "Hello from Docker Multi-stage Build Lab!\n"

    if response.Body.String() != expected {
        t.Errorf("Expected body %q, got %q",
            expected, response.Body.String())
    }
}

```

### 83.8. Go Module Configuration

Source file:

```text
docker/multistage-lab/go.mod
```


```go
module example.com/devops/multistage-lab

go 1.23

```

### 83.9. Docker Build Context Exclusions

Source file:

```text
docker/multistage-lab/.dockerignore
```


```text
debug.log
.git
*.tmp

```

## 84. Complete Workflow Execution Reference

### 84.1. Workflow Trigger Layer

The workflow begins by defining its
supported triggering events.

The supported events are:

- Relevant pushes to main.
- Relevant pull requests targeting main.
- Manual workflow execution.

The event determines whether only CI
or both CI and CD are eligible to execute.

The configured path filters prevent
unrelated repository changes from
triggering the Docker workflow.

The Docker README is outside the
configured application path filter.

### 84.2. CI Job Execution Sequence

| Order | Operation | Required outcome |
|---:|---|---|
| 1 | Repository checkout | Source files available |
| 2 | Go unit tests | All tests pass |
| 3 | Production Docker build | Image created |
| 4 | Image inspection | Metadata retrieval succeeds |
| 5 | Runtime smoke test | Healthy container and expected response |
| 6 | Trivy vulnerability scan | Configured security policy passes |
| 7 | Image versioning | Original and tagged image IDs match |
| 8 | Image export | Required archive and metadata generated |
| 9 | Artifact upload | Delivery artifact available |

The export and upload operations are
conditional on an eligible main branch
push event.

The other CI validation operations
can execute during pull request and
manual workflow runs.

### 84.3. CD Job Execution Sequence

| Order | Operation | Required outcome |
|---:|---|---|
| 1 | Artifact download | Named CI artifact available |
| 2 | Artifact validation | Required files and checksum valid |
| 3 | Docker image loading | Expected image reference restored |
| 4 | Image identity comparison | Original and loaded IDs match |
| 5 | Azure OIDC authentication | Azure access context established |
| 6 | ACR authentication | Registry login succeeds |
| 7 | Docker image publishing | Versioned image stored in ACR |

The delivery job requires successful
completion of the CI job.

It is also restricted to main branch
push events.

### 84.4. CI and CD Dependency Graph

```mermaid
flowchart LR
    A[GitHub Event] --> B[CI Job]
    B --> C{CI Successful?}
    C -->|No| D[Delivery Not Executed]
    C -->|Yes| E{Eligible Main Push?}
    E -->|No| F[CI Only]
    E -->|Yes| G[CD Job]
    G --> H[ACR Published Image]
```

The diagram describes the intended
workflow control flow.

The event and job dependency conditions
are separate controls.

### 84.5. Failure Handling Matrix

| Failure | Expected pipeline behavior |
|---|---|
| Unit test failure | Stop ordinary subsequent CI steps |
| Docker build failure | Do not inspect or run the missing image |
| Image inspection failure | Skip subsequent smoke test |
| Smoke test failure | Do not proceed to ordinary security and delivery steps |
| Trivy policy failure | Do not generate a delivery artifact |
| Image identity mismatch during tagging | Fail image versioning |
| Image archive export failure | Do not upload a valid delivery artifact |
| Artifact upload failure | CI job fails |
| Artifact download failure | Delivery job fails |
| Missing artifact file | Delivery validation fails |
| Archive checksum mismatch | Do not load the invalid archive |
| Loaded image ID mismatch | Do not continue to Azure authentication |
| Azure authentication failure | Do not perform ordinary ACR login and push |
| ACR authentication failure | Do not perform ordinary image publishing |
| Docker push failure | Delivery job fails |

The table describes the implemented
failure propagation design.

Not every failure condition was
deliberately reproduced.

Observed positive and negative
validation results are documented
in the following sections.

## 85. Workflow Configuration Syntax

### 85.1. YAML Structure

YAML represents structured configuration
using mappings, sequences and indentation.

For example:

```yaml
jobs:
  ci:
    runs-on: ubuntu-latest
```

The jobs mapping contains a job
identified as ci.

The runs-on property belongs to
that job.

Incorrect indentation can change
the structure or invalidate the
configuration.

### 85.2. Job Identifier Versus Display Name

```yaml
ci:
  name: Continuous Integration
```

The ci identifier is used by other
workflow configuration properties.

The name property provides the
human-readable job display name.

The delivery dependency references
the identifier:

```yaml
needs: ci
```

It does not reference the human-readable
display name.

### 85.3. Step Sequences

Workflow steps are represented
using a YAML sequence.

For example:

```yaml
steps:
  - name: Checkout source code
    uses: actions/checkout@v6

  - name: Display information
    run: echo "Example"
```

The hyphen introduces a sequence item.

Each item represents a workflow step.

### 85.4. Action Invocation

```yaml
uses: actions/checkout@v6
```

The uses property invokes a
reusable GitHub Action.

The action reference identifies:

- Action owner.
- Action repository.
- Selected version reference.

The selected version can be a
tag, branch or commit reference.

Immutable commit references provide
stronger control over action source
identity than mutable version tags.

### 85.5. Action Inputs

```yaml
with:
  name: production-docker-image
  retention-days: 1
```

The with mapping supplies inputs
to the selected action.

The action defines which input
names and values are supported.

These inputs are not automatically
ordinary Bash variables.

### 85.6. Shell Execution

```yaml
run: |
  echo "First command"
  echo "Second command"
```

The run property executes shell
commands.

The pipe character introduces a
YAML literal block scalar.

The following indented lines become
the script content.

This allows multiple shell commands
to be included in one workflow step.

### 85.7. Environment Variables

```yaml
env:
  TRIVY_IMAGE_SRC: docker
```

The env mapping supplies environment
variables to the relevant execution
scope.

The scope can be a workflow,
job or step, depending on where
the mapping is declared.

The Trivy image source variable
was configured for the scanning step.

### 85.8. GitHub Actions Expressions

GitHub Actions expressions use
the following syntax:

```text
${{ expression }}
```

An example from the implementation is:

```yaml
client-id: ${{ vars.ACR_AZURE_CLIENT_ID }}
```

The vars context retrieves a
configured repository variable.

Another example is:

```yaml
path: ${{ runner.temp }}/docker-image-artifact/
```

The runner context supplies
information about the execution
environment.

GitHub Actions evaluates these
expressions before the corresponding
configuration is used.

### 85.9. Bash Variables

Bash variables use a different
syntax.

```bash
IMAGE_NAME="devops-go"

echo "$IMAGE_NAME"
```

The variable is created and
expanded by the shell.

A variable created inside one
run step is not automatically
available in every subsequent
run step.

Each run step normally executes
in a separate shell process.

The workflow therefore reconstructs
required image references in the
steps that need them.

### 85.10. Persistent Step Data

GitHub Actions supports mechanisms
for transferring values between
steps and jobs.

Examples include:

- GITHUB_ENV.
- GITHUB_OUTPUT.
- Step outputs.
- Job outputs.
- Workflow artifacts.

The implemented Docker image
transfer used workflow artifacts.

The image identifier was stored
inside image-id.txt.

The image archive checksum was
stored inside production-image.tar.sha256.

The complete image reference could
be reconstructed from the registry
hostname, repository name and
GITHUB_SHA.

### 85.11. Conditional Expressions

The delivery condition was:

```yaml
if: github.event_name == 'push' && github.ref == 'refs/heads/main'
```

The expression uses:

- Equality comparisons.
- String values.
- The logical AND operator.

The condition evaluates to true
only when both explicit event
requirements are satisfied.

Normal success-dependent execution
also applies.

The condition is evaluated by
GitHub Actions.

It is not a Bash if statement.

### 85.12. Bash Conditional Expressions

The image identity comparison used
a Bash conditional expression.

```bash
if [ "$ORIGINAL_IMAGE_ID" != "$LOADED_IMAGE_ID" ]; then
  echo "Image identity validation failed"
  exit 1
fi
```

The shell evaluates the two
variable values.

The conditional controls script
execution within the workflow step.

The exit statement returns an
unsuccessful status to GitHub Actions.

This is different from a GitHub
Actions job-level if condition.

### 85.13. Shell Failure Propagation

The workflow execution logs showed
Bash execution with failure handling
options, including:

```text
-e
-o pipefail
```

The -e option causes the shell to
exit on many unhandled unsuccessful
command results.

Its behavior has exceptions for
certain conditional and compound
command contexts.

The pipefail option causes a
pipeline to return an unsuccessful
status when a relevant command
within the pipeline fails.

Explicit validation conditions
and exit statements were also used
where required.

### 85.14. Shell Quoting

The workflow consistently quoted
important variable expansions.

For example:

```bash
docker push "$FULL_IMAGE_NAME"
```

Quoting prevents the shell from
splitting the expanded value into
multiple arguments.

It also prevents unintended pathname
expansion in ordinary quoted
variable usage.

The fully qualified image reference
is passed to Docker as one argument.

### 85.15. Command Substitution

Command substitution uses:

```bash
VALUE=$(command)
```

The shell executes the command
and captures its standard output.

The implementation used this
mechanism to retrieve:

- Git commit identifiers.
- Docker image identifiers.
- Azure resource identifiers.
- Azure application identifiers.
- HTTP response content.

Command substitution removes
trailing newline characters from
the captured output.

## 86. Workflow Variables and Constants

### 86.1. Application and Registry Constants

| Name | Value or source |
|---|---|
| IMAGE_NAME | devops-go |
| IMAGE_TAG | GITHUB_SHA |
| ACR_LOGIN_SERVER | acrdockercicdlab2026.azurecr.io |
| FULL_IMAGE_NAME | Registry/repository:Git-SHA |
| CONTAINER_NAME | devops-go-ci-test |
| ARTIFACT_DIR | RUNNER_TEMP/docker-image-artifact |
| EXPECTED | Expected application HTTP response |

These values describe the
implemented application and
delivery configuration.

### 86.2. Authentication Repository Variables

| Variable | Purpose |
|---|---|
| ACR_AZURE_CLIENT_ID | Select the Docker Entra application |
| ACR_AZURE_TENANT_ID | Select the Microsoft Entra tenant |
| ACR_AZURE_SUBSCRIPTION_ID | Select the Azure subscription |

These variables are identifiers.

They are not client secrets.

The OIDC token is obtained during
workflow execution.

### 86.3. Generated Artifact Files

| Filename | Generated by | Consumed by |
|---|---|---|
| production-image.tar | CI | CD |
| production-image.tar.sha256 | CI | CD |
| image-id.txt | CI | CD |

The files provide the explicit
data transfer mechanism between
the independent jobs.

### 86.4. Selected Action Versions

| Action | Final reference |
|---|---|
| Repository checkout | actions/checkout@v6 |
| Vulnerability scanning | aquasecurity/trivy-action@v0.36.0 |
| Artifact upload | actions/upload-artifact@v6 |
| Artifact download | actions/download-artifact@v7 |
| Azure authentication | azure/login@v3.1.0 |

The Trivy executable version was
separately configured as v0.77.0.

These references describe the
completed historical implementation.

They should be reviewed for
compatibility and security before
future reuse.

## 87. Complete Pipeline Security Boundaries

### 87.1. Source Code Boundary

The application source code is
retrieved from GitHub.

Repository access controls determine
who can modify the source code
and workflow definitions.

The pipeline does not independently
replace repository governance.

### 87.2. CI Validation Boundary

The CI job validates application
behavior, image construction,
runtime execution and the selected
vulnerability policy.

It does not receive the explicit
OIDC token permission required
for the Azure delivery identity.

### 87.3. Artifact Boundary

The artifact transfer includes
checksum and image identity
validation.

These controls detect unexpected
archive or image identity changes
relative to the supplied expected
values.

They do not provide independently
signed artifact provenance.

### 87.4. Identity Boundary

The Docker delivery identity is
separate from the Terraform identity.

The Docker Service Principal has
the registry-scoped AcrPush assignment.

The configured Federated Credential
trusts the selected repository and
main branch context.

The credential does not exclusively
restrict authentication to the
Docker workflow filename.

### 87.5. Registry Boundary

Azure Container Registry requires
authenticated access.

The registry admin account and
anonymous pull were disabled.

The registry used public network
access for the GitHub-hosted runner.

The selected permission mode
provided registry-level authorization.

### 87.6. Runtime Deployment Boundary

The pipeline publishes an image.

It does not deploy the application
to a persistent runtime environment.

The runtime security flags used
during smoke testing must be
represented separately in a future
deployment configuration.

Kubernetes and Azure Kubernetes
Service deployment are subsequent
roadmap topics.

## 88. Documentation Snapshot Generation

### 88.1. Direct File Inclusion

The complete source listings in
Section 83 were generated directly
from the repository files.

The documentation generation used
a shell command group containing:

```bash
{
  printf '\n```yaml\n'
  cat .github/workflows/docker-ci-cd.yml
  printf '\n```\n'
} >> docker/README.md
```

This example documents the
generation mechanism.

It is not necessary to execute
it again.

### 88.2. Shell Command Group

The braces group several shell
commands together.

The output of the group is
redirected into the README.

Unlike a subshell, a brace group
normally executes within the
current shell environment.

### 88.3. printf Command

The printf command produces
formatted output.

The newline escape sequence:

```text
\n
```

inserts a newline character.

The generated output includes
Markdown code fence delimiters.

The language identifier enables
syntax highlighting in Markdown
renderers that support it.

### 88.4. cat Command

The cat command reads the
existing source file.

Its content is written to
standard output.

The command does not modify
the source file.

### 88.5. Append Redirection

The redirection operator:

```text
>>
```

appends output to an existing file.

This differs from:

```text
>
```

which normally truncates the
destination file before writing.

Append redirection was used to
preserve the existing Docker
README documentation.

### 88.6. Documentation Consistency

Direct file inclusion avoids
manually reconstructing the
complete final workflow.

The resulting listings preserve
the actual source file content.

The earlier explanatory examples
remain useful for understanding
individual implementation stages.

Where formatting or diagnostic
messages differ, the actual
repository files and direct
snapshots are authoritative.

---

## 89. Final Pipeline Validation

### 89.1. Validation Objective

The final validation phase
evaluates the behavior of the
complete CI/CD implementation.

A syntactically valid workflow
does not necessarily represent
a correctly functioning pipeline.

The validation must cover both
successful and unsuccessful
execution scenarios.

The primary objectives are:

- Verify successful CI execution.
- Verify container image creation.
- Verify container security scanning.
- Verify image versioning.
- Verify successful registry delivery.
- Verify manual workflow execution.
- Verify failure propagation.
- Verify protection against
  unintended image publication.

### 89.2. Positive and Negative Testing

Pipeline validation includes
two complementary approaches.

Positive testing verifies that
the expected operations succeed
under valid conditions.

Negative testing verifies that
invalid conditions are detected
and that subsequent operations
are prevented when necessary.

Both approaches are required
to establish confidence in
the delivery process.

A pipeline that succeeds under
normal conditions but continues
after a failed validation step
cannot be considered reliable.

### 89.3. Validation Boundaries

The validation covers the
application delivery pipeline
implemented in this lesson.

The pipeline delivers a
versioned container image
to Azure Container Registry.

Publishing a container image
does not automatically mean
that the application has been
deployed to a runtime environment.

Registry delivery and runtime
deployment are separate
operational responsibilities.

---

## 90. Successful Pipeline Execution

### 90.1. Continuous Integration Validation

The CI stage validates the
application before container
delivery is permitted.

The purpose of this stage
is to identify application
problems early in the
delivery process.

Successful application validation
provides the foundation for
subsequent container operations.

### 90.2. Container Validation

Container validation extends
the verification process beyond
the application source code.

A container image must be
successfully constructed and
evaluated against the configured
security scanning requirements.

Application correctness and
container security are separate
validation concerns.

Passing application tests does
not automatically establish
container security.

### 90.3. Delivery Validation

The delivery stage publishes
the resulting container image
when the configured workflow
conditions permit publication.

A successful workflow execution
provides evidence that the
configured operations completed.

However, the destination registry
must also be inspected.

This confirms that the expected
artifact exists outside the
GitHub Actions execution environment.

### 90.4. Registry Confirmation

The registry contained the expected
application repository:

```text
devops-go
```

The expected version tag was:

```text
a8a076d680169162ea42ec82cc5957068ece4231
```

The registry inspection confirmed
that the published image existed.

This established successful delivery
beyond the GitHub Actions runner.

### 90.5. Artifact Traceability

The version tag corresponds
to a Git commit SHA.

This versioning strategy creates
a relationship between the
application source revision
and the published container image.

The relationship supports:

- Artifact identification.
- Troubleshooting.
- Release investigation.
- Version comparison.
- Rollback preparation.
- Operational traceability.

A Git SHA tag identifies the
intended source revision.

It must not be confused with
the container image digest.

A digest identifies container
content, whereas a Git SHA
identifies a Git object.

A registry tag can also be
reassigned unless registry
policies prevent modification.

---

## 91. Manual Workflow Execution

### 91.1. Manual Trigger

GitHub Actions supports manual
workflow execution through the
workflow_dispatch event.

The corresponding workflow
configuration can include:

```yaml
on:
  workflow_dispatch:
```

This is an isolated example
of the manual trigger syntax.

It is not a replacement for
the complete workflow trigger
configuration.

### 91.2. Purpose of Manual Execution

Manual execution allows an
authorized operator to initiate
a workflow without creating
a new application commit.

Typical use cases include:

- Operational verification.
- Pipeline troubleshooting.
- Repeating validation.
- Investigating transient failures.
- Controlled workflow execution.

A manual trigger provides an
additional execution mechanism.

It does not automatically bypass
workflow conditions.

### 91.3. Event Context

GitHub Actions exposes information
about the event responsible
for initiating a workflow.

The following expression identifies
the triggering event:

```yaml
${{ github.event_name }}
```

For a manually initiated workflow,
the event name is:

```text
workflow_dispatch
```

A push-triggered workflow uses
the following event name:

```text
push
```

The distinction allows workflow
conditions to differentiate
between execution scenarios.

### 91.4. Reference Context

The following expression identifies
the Git reference associated
with a workflow execution:

```yaml
${{ github.ref }}
```

An example reference is:

```text
refs/heads/main
```

The reference identifies the
branch or other Git reference
associated with the event.

The event name and Git reference
represent different information.

A workflow can execute against
the main branch without being
triggered by a push event.

### 91.5. Execution and Publication

Workflow execution and artifact
publication are separate operations.

A manually triggered workflow
can perform validation without
necessarily publishing a new
container image.

The actual behavior depends
on the conditions defined
in the workflow.

This separation prevents every
validation operation from
automatically becoming a
delivery operation.

### 91.6. Manual Execution Validation

Manual workflow execution was
included in the final pipeline
validation process.

The purpose was to verify
that the workflow could be
initiated independently of
a new application commit.

The registry was also inspected
to verify that the validation
scenario did not introduce
an unintended image version.

---

## 92. Intentional CI Failure

### 92.1. Negative Validation Scenario

A successful pipeline execution
demonstrates the expected
positive execution path.

It does not independently
demonstrate correct failure
handling.

An intentional CI failure
was therefore included in
the validation process.

The objective was to verify
that an application validation
failure prevents inappropriate
continuation of the delivery
process.

### 92.2. Branch Isolation

The intentional failure scenario
was performed on a separate
Git branch.

Branch isolation allows controlled
experimentation without directly
introducing the invalid application
state into the main branch.

This approach is useful for:

- Pipeline failure testing.
- Application experimentation.
- Configuration validation.
- Troubleshooting.
- Protecting the primary branch.

Branch isolation does not
automatically prevent registry
publication.

Publication restrictions must
also be implemented through
appropriate workflow conditions.

### 92.3. Failure Detection

GitHub Actions evaluates the
exit status of executed commands.

A successful command normally
returns exit status zero.

A failed command normally
returns a non-zero exit status.

For example:

```bash
exit 0
```

represents successful termination.

The following command:

```bash
exit 1
```

represents unsuccessful termination.

These commands illustrate
shell exit status behavior.

They are not a reconstruction
of the exact application change
used during the failure test.

### 92.4. Step Failure

When a workflow step fails,
GitHub Actions normally marks
that step as unsuccessful.

Subsequent ordinary steps
are normally skipped unless
their conditions explicitly
permit execution after failure.

This behavior is important
because later operations may
depend on the successful
completion of earlier operations.

### 92.5. Job Dependencies

GitHub Actions supports
dependencies between jobs
through the needs keyword.

A simplified example is:

```yaml
jobs:
  ci:
    runs-on: ubuntu-latest
    steps:
      - run: echo "Application validation"

  cd:
    needs: ci
    runs-on: ubuntu-latest
    steps:
      - run: echo "Artifact delivery"
```

The cd job depends on the
successful completion of
the ci job under normal
execution conditions.

If the ci job fails, the
dependent cd job is normally
skipped.

This example illustrates
dependency behavior.

The actual repository workflow
remains the authoritative
implementation.

### 92.6. Failure Propagation

Failure propagation ensures
that an unsuccessful validation
result affects dependent
pipeline operations.

Without appropriate failure
propagation, a pipeline could
continue processing an invalid
application state.

This could result in:

- Invalid container artifacts.
- Unnecessary registry operations.
- Incorrect delivery results.
- Increased troubleshooting effort.
- Reduced confidence in automation.

The intentional failure scenario
validates this protective behavior.

### 92.7. Failed and Skipped Operations

A failed operation and a
skipped operation represent
different execution outcomes.

A failed operation was executed
but did not complete successfully.

A skipped operation was not
executed because its execution
requirements were not satisfied.

A skipped delivery operation
can therefore represent the
correct pipeline behavior
following a validation failure.

A skipped operation should not
automatically be interpreted
as a pipeline configuration
problem.

The triggering event, job
dependencies and execution
conditions must be considered.

---

## 93. Azure Container Registry Verification

### 93.1. Independent Destination Validation

The GitHub Actions interface
provides information about
workflow execution.

Azure Container Registry provides
information about stored
container artifacts.

Both perspectives are useful
during pipeline validation.

The workflow execution result
describes the automation process.

The registry inspection describes
the resulting artifact state.

### 93.2. Repository Inspection

Azure CLI provides commands
for inspecting repositories
stored in Azure Container Registry.

The general command syntax is:

```bash
az acr repository list \
  --name <registry-name> \
  --output table
```

The registry name must be
replaced with the actual
Azure Container Registry name.

The command lists container
repositories available in
the specified registry.

The expected application
repository was:

```text
devops-go
```

### 93.3. Tag Inspection

The tags associated with
the application repository
can be inspected using:

```bash
az acr repository show-tags \
  --name <registry-name> \
  --repository devops-go \
  --output table
```

The name argument identifies
the Azure Container Registry.

The repository argument identifies
the application image repository.

The output argument controls
the presentation format.

The command is a read-only
inspection operation.

It does not publish, modify
or delete container images.

### 93.4. Expected Version

The previously published
application version was
identified by the following tag:

```text
a8a076d680169162ea42ec82cc5957068ece4231
```

This tag provides a reference
for evaluating subsequent
registry observations.

### 93.5. Verification After Manual Execution

The registry was inspected
after the manual workflow
validation scenario.

The objective was to verify
that manual execution did
not introduce an unintended
container image version.

This confirms the distinction
between executing a workflow
and publishing an artifact.

### 93.6. Verification After CI Failure

The registry was also inspected
in relation to the intentional
CI failure scenario.

The objective was to verify
that the unsuccessful validation
did not result in a new
published application version.

This provides destination-level
verification of the pipeline
failure protection mechanism.

### 93.7. Verification Limitations

Inspecting repository tags
can establish whether an
additional visible version
tag exists.

Tag inspection alone does not
necessarily establish that no
registry write operation occurred.

For example, an existing tag
could be reassigned to a
different image digest.

More comprehensive verification
can include:

- Manifest inspection.
- Digest comparison.
- Registry diagnostic logs.
- Registry operation auditing.

These additional mechanisms
provide stronger evidence
when strict artifact immutability
or audit requirements apply.

The validation performed in
this lesson focused on the
expected application version
and the absence of an
unintended new version.

---

## 94. Pipeline Validation Summary

### 94.1. Validation Scenarios

The final validation process
covered the following scenarios:

| Scenario | Expected behavior |
| --- | --- |
| Valid application changes | CI validation succeeds |
| Valid container build | Container image is created |
| Security validation | Configured security requirements are evaluated |
| Eligible delivery execution | Versioned image is published |
| Manual workflow execution | Workflow executes without unintended publication |
| Intentional CI failure | Application validation fails |
| Dependent delivery after CI failure | Delivery is prevented |
| Registry inspection | Expected application version remains available |

### 94.2. Defense in Depth

Pipeline reliability is achieved
through multiple complementary
validation mechanisms.

Application tests evaluate
application behavior.

Container builds evaluate
container construction.

Security scanning evaluates
known vulnerabilities according
to the configured scanner policy.

Job dependencies control
execution ordering.

Workflow conditions control
execution eligibility.

Registry inspection verifies
the resulting artifact state.

No individual mechanism replaces
all other validation mechanisms.

### 94.3. Operational Significance

A production-oriented delivery
pipeline must handle both
successful and unsuccessful
execution scenarios.

Successful execution demonstrates
the ability to deliver
an application artifact.

Unsuccessful execution demonstrates
the ability to reject invalid
application states.

Controlled publication prevents
unintended artifact delivery.

Versioned images support
traceability between source
revisions and delivered artifacts.

Independent registry inspection
provides additional confidence
in the delivery result.

### 94.4. Final Validation Conclusion

The final validation phase
established the expected
behavior of the implemented
application delivery pipeline.

The validation included
successful execution, manual
execution and intentional
CI failure testing.

Azure Container Registry
inspection was used to verify
the expected published
application version and check
for unintended new versions.

The resulting implementation
demonstrates the fundamental
principles of controlled,
validated and traceable
container image delivery.

---

## 95. Final Pipeline Architecture

### 95.1. Architecture Overview

The implementation developed
during this lesson combines
application validation,
containerization, security
validation and automated
artifact delivery.

GitHub Actions provides
the automation platform.

Docker provides the
container image format
and build mechanism.

Azure Container Registry
provides centralized
container artifact storage.

Git provides source control
and source revision identification.

Together, these components
establish a controlled
application delivery process.

### 95.2. Logical Delivery Flow

The following diagram represents
the logical delivery process:

```text
Application Source Code
          |
          v
    Git Repository
          |
          v
    GitHub Actions
          |
          v
 Application Validation
          |
          v
    Container Build
          |
          v
 Container Security Scan
          |
          v
 Publication Eligibility
          |
          v
 Azure Container Registry
```

This diagram represents
logical responsibilities.

It does not replace the
actual workflow definition
or describe every individual
workflow step.

### 95.3. Source Control Responsibility

The Git repository contains
the application source code
and the automation configuration.

Changes to the application
and changes to the delivery
process can therefore be
managed through version control.

Version control provides:

- Change history.
- Source revision identification.
- Configuration traceability.
- Branch isolation.
- Collaboration support.
- Recovery of previous revisions.

The repository is the source
of truth for the versioned
application and workflow files.

### 95.4. Automation Responsibility

GitHub Actions coordinates
the execution of the
configured delivery operations.

The workflow defines:

- Triggering events.
- Execution environments.
- Validation commands.
- Job dependencies.
- Execution conditions.
- Container operations.
- Artifact publication.

The automation platform
reduces the need for
manual execution of individual
delivery commands.

Automation does not eliminate
the need for configuration
review and operational monitoring.

### 95.5. Container Responsibility

Docker packages the application
and its required runtime
environment into a container image.

The resulting artifact can
be stored and distributed
independently of the original
build environment.

Containerization provides
a standardized mechanism
for application packaging.

It does not automatically
guarantee application correctness,
security or runtime availability.

These properties require
additional validation and
operational controls.

### 95.6. Registry Responsibility

Azure Container Registry
stores published container images.

The registry provides a
centralized location from
which authorized consumers
can retrieve application artifacts.

The registry is responsible
for artifact storage
and distribution.

It does not independently
execute the application.

A separate runtime platform
is required to run the
published container image.

---

## 96. Continuous Integration and Continuous Delivery

### 96.1. Continuous Integration

Continuous Integration focuses
on validating application changes
through automated operations.

The objective is to identify
problems before invalid changes
progress further through the
delivery process.

Typical CI responsibilities include:

- Source code retrieval.
- Dependency preparation.
- Application compilation.
- Automated testing.
- Validation result reporting.

The exact operations depend
on the application technology
and repository configuration.

### 96.2. Continuous Delivery

Continuous Delivery focuses
on preparing validated application
artifacts for subsequent release
or deployment.

In this implementation,
the delivery boundary is
the publication of a versioned
container image to Azure
Container Registry.

The resulting image becomes
available for subsequent
deployment operations.

### 96.3. Continuous Deployment

Continuous Deployment extends
the automated process into
a runtime environment.

Depending on the architecture,
a deployment target could be:

- Azure Container Apps.
- Azure Kubernetes Service.
- Azure App Service.
- A virtual machine.
- Another container platform.

These platforms represent
possible deployment targets.

Their implementation is not
established by successful
registry publication alone.

### 96.4. Implemented Delivery Boundary

The completed pipeline
demonstrates automated application
validation and container
artifact delivery.

It must not be interpreted
as evidence of a complete
production deployment platform.

Runtime deployment, application
availability and production
monitoring represent additional
responsibilities.

This distinction is important
when designing and describing
CI/CD architectures.

---

## 97. Security and Delivery Controls

### 97.1. Security as a Pipeline Responsibility

Security validation should
be integrated into the
application delivery process.

Performing security validation
before artifact publication
can reduce the likelihood
of distributing images that
violate the configured
security requirements.

Security validation is
a continuous responsibility.

It is not a one-time
configuration activity.

### 97.2. Container Security Scanning

Container security scanners
inspect container artifacts
for known security issues.

The results depend on:

- Scanner capabilities.
- Vulnerability databases.
- Database update frequency.
- Container image contents.
- Configured severity thresholds.
- Configured exclusion policies.

A successful scan indicates
that the image satisfied
the configured scanner policy
at the time of execution.

It does not prove that
the image contains no
security vulnerabilities.

### 97.3. Newly Discovered Vulnerabilities

A container image can pass
security validation and later
be associated with newly
discovered vulnerabilities.

The image contents may remain
unchanged while vulnerability
knowledge evolves.

Previously published images
may therefore require
additional security evaluation.

Regular rebuilding and
rescanning can form part
of an ongoing maintenance
strategy.

### 97.4. Authentication

Registry authentication establishes
the identity used to perform
registry operations.

Authentication must be
distinguished from authorization.

Authentication answers:

```text
Who is performing the operation?
```

Authorization answers:

```text
Is this identity permitted
to perform the operation?
```

Successful authentication does
not automatically grant
permission to publish
container images.

### 97.5. Least Privilege

Automation identities should
receive only the permissions
required to perform their
intended operations.

A pipeline responsible for
container publication should
not automatically receive
administrative access to
unrelated Azure resources.

Excessive permissions increase
the potential impact of
credential compromise or
automation configuration errors.

The principle of least
privilege reduces this exposure.

### 97.6. Sensitive Information

Authentication credentials and
other sensitive configuration
must not be committed
to the Git repository.

Sensitive values must not
be exposed through:

- Application source code.
- Workflow definitions.
- Dockerfiles.
- Container image layers.
- Workflow diagnostic output.
- README documentation.
- Git commit history.

Appropriate secret management
and identity mechanisms should
be used according to the
authentication architecture.

### 97.7. Publication Conditions

Publication conditions determine
whether a particular workflow
execution is eligible to
publish an application artifact.

These conditions can evaluate
information such as:

- Triggering event.
- Git reference.
- Previous job results.
- Explicit workflow inputs.

The exact conditions are
defined by the repository
workflow implementation.

Publication eligibility should
be treated as a separate
control from successful
application validation.

### 97.8. Branch Protection

Branch-based workflow conditions
can restrict artifact publication
to designated Git references.

However, workflow conditions
and GitHub branch protection
are different mechanisms.

Workflow conditions control
automation execution.

Branch protection controls
permitted changes to
protected Git branches.

A production-oriented repository
may require both mechanisms.

Branch protection is presented
here as an additional
operational consideration,
not as confirmation that
specific repository protection
rules were configured.

---

## 98. Container Artifact Versioning

### 98.1. Version Identification

Container image versioning
allows individual application
artifacts to be identified.

The implemented Git SHA
versioning approach associates
the image tag with a
specific source revision.

This relationship supports
investigation of the source
code associated with a
published application artifact.

### 98.2. Versioned Artifact Benefits

Versioned container artifacts
support:

- Source revision traceability.
- Controlled release selection.
- Troubleshooting.
- Artifact comparison.
- Deployment investigation.
- Rollback preparation.

These benefits are particularly
important when multiple
application versions exist
in the same registry.

### 98.3. Tags and Digests

A container image tag is
a human-readable reference.

A container image digest
identifies specific image
manifest content.

A tag may be reassigned
unless appropriate registry
controls prevent modification.

A digest provides a stronger
content-specific reference.

For strict deployment
reproducibility, digest-based
references can be considered.

### 98.4. Versioning and Reproducibility

A Git SHA identifies
a source revision.

It does not guarantee that
rebuilding the same revision
will always produce identical
container image content.

Build results can also
depend on:

- Base image versions.
- Dependency versions.
- Build tools.
- External package repositories.
- Build configuration.
- Build-time metadata.

Reproducible builds require
additional control over
these inputs.

### 98.5. Rollback Preparation

Previously published container
images can support rollback
operations.

A rollback normally involves
selecting a previously validated
artifact and deploying it
to the runtime environment.

The existence of a previous
container image does not
automatically guarantee that
rollback will succeed.

Additional considerations include:

- Application configuration.
- Database compatibility.
- External dependencies.
- Runtime infrastructure.
- Data migration compatibility.

The implemented registry
delivery process provides
a foundation for rollback.

A complete rollback procedure
requires a deployment architecture.

---

## 99. Pipeline Troubleshooting

### 99.1. Troubleshooting Approach

Pipeline troubleshooting should
begin by identifying the
first unexpected execution
result.

Later failures or skipped
operations may be consequences
of an earlier problem.

Investigating the first
failure reduces unnecessary
changes to unrelated
pipeline components.

### 99.2. Workflow Does Not Start

If an expected workflow
execution does not appear,
possible investigation areas
include:

- Workflow file location.
- Workflow YAML syntax.
- Configured triggering events.
- Branch filters.
- Repository Actions settings.
- Manual trigger availability.

A missing workflow execution
must be distinguished from
a workflow that started
and subsequently failed.

### 99.3. Application Validation Failure

If application validation fails,
the investigation should focus
on the relevant CI logs.

Possible causes include:

- Compilation errors.
- Failed automated tests.
- Missing dependencies.
- Incorrect working directory.
- Application configuration errors.
- Incompatible tool versions.

The application validation
problem should be understood
before modifying unrelated
container or registry settings.

### 99.4. Container Build Failure

If the container build fails,
the Docker build output
should be inspected.

Possible investigation areas
include:

- Dockerfile instructions.
- Build context.
- Referenced source files.
- Base image availability.
- Dependency installation.
- Build-time configuration.
- File permissions.

A successful application
validation result does not
guarantee a successful
container build.

### 99.5. Container Security Failure

If the security scanner
rejects an image, the
scanner output should
be investigated.

Relevant information includes:

- Affected package.
- Installed package version.
- Vulnerability identifier.
- Vulnerability severity.
- Available fixed version.
- Scanner policy.

The appropriate remediation
depends on the reported
security issue.

Disabling security validation
should not be treated as
the default troubleshooting
solution.

### 99.6. Registry Authentication Failure

If registry authentication
fails, the investigation
should focus on the
configured authentication
mechanism.

Possible investigation areas
include:

- Identity configuration.
- Authentication configuration.
- Credential validity.
- Registry identification.
- Azure subscription context.
- Network connectivity.

Authentication failures must
be distinguished from
authorization failures.

### 99.7. Registry Authorization Failure

If authentication succeeds
but publication is denied,
the identity permissions
should be investigated.

Possible causes include:

- Missing publication permissions.
- Incorrect permission scope.
- Registry access restrictions.
- Incorrect identity selection.
- Registry authorization configuration.

Granting broad administrative
permissions should not be
the default remediation.

The required permission
should be identified first.

### 99.8. Delivery Job Is Skipped

A skipped delivery job
does not necessarily represent
an implementation error.

The investigation should
include:

- Previous job results.
- Job dependencies.
- Triggering event.
- Git reference.
- Publication conditions.

The delivery job may
have been correctly prevented
from executing.

The expected behavior must
be compared with the
actual execution context.

### 99.9. Expected Image Is Missing

If a workflow reports
successful execution but
the expected image cannot
be found, the following
information should be checked:

- Whether publication executed.
- Target registry name.
- Target repository name.
- Expected image tag.
- Publication command output.
- Registry inspection results.

A successful validation-only
workflow does not necessarily
produce a published image.

### 99.10. Troubleshooting Sequence

A systematic investigation
can follow this sequence:

```text
1. Identify the workflow event.
2. Identify the source revision.
3. Inspect workflow execution.
4. Locate the first failure.
5. Inspect the relevant logs.
6. Identify the affected component.
7. Correct the underlying problem.
8. Repeat the relevant validation.
9. Verify the resulting artifact.
```

This sequence represents
a general troubleshooting
methodology.

The appropriate commands
depend on the observed
failure and affected component.

---

## 100. Operational Maintenance

### 100.1. Maintenance Responsibility

A functioning pipeline requires
ongoing maintenance.

Application dependencies,
container base images,
automation tools and
cloud services evolve
over time.

A pipeline that operates
successfully today may
require updates in the future.

### 100.2. Dependency Maintenance

Application dependencies should
be reviewed periodically.

Maintenance activities can
include:

- Security updates.
- Compatibility evaluation.
- Dependency version updates.
- Removal of unused dependencies.
- Automated test execution.

Dependency updates should
be validated before
artifact publication.

### 100.3. Base Image Maintenance

Container base images should
be reviewed for security
and compatibility updates.

A base image update can
change the resulting container
artifact even when the
application source code
remains unchanged.

Updated images should be
rebuilt and validated
through the configured
delivery pipeline.

### 100.4. Workflow Maintenance

GitHub Actions workflow
dependencies and execution
environments require periodic
review.

Maintenance considerations include:

- Action version updates.
- Runner image changes.
- Deprecated features.
- Authentication changes.
- Permission requirements.
- Security recommendations.

Workflow modifications should
be treated as versioned
infrastructure and automation
changes.

### 100.5. Registry Maintenance

Container registries accumulate
artifacts over time.

Registry maintenance can
include:

- Repository inventory.
- Image version review.
- Storage usage monitoring.
- Artifact retention planning.
- Removal of obsolete artifacts.
- Access permission review.

Artifact deletion must
consider existing deployment
and rollback requirements.

An old image is not
necessarily an unused image.

### 100.6. Cost Awareness

Cloud resource costs and
automation usage should
be monitored.

Potential cost sources include:

- Container registry service tier.
- Registry storage consumption.
- Applicable network transfers.
- GitHub Actions usage.
- Additional cloud services.

Actual costs depend on
the configured resources,
usage levels and applicable
service pricing.

A learning environment
should not be assumed
to be cost-free.

### 100.7. Resource Lifecycle

Learning resources should
be reviewed when practical
exercises are completed.

Before deleting resources,
the following dependencies
should be considered:

- Other learning exercises.
- Existing application artifacts.
- Automation configuration.
- Authentication dependencies.
- Future deployment exercises.

Resource cleanup is a
separate operational decision.

The documentation process
does not itself delete
Azure resources.

### 100.8. Documentation Maintenance

Documentation should remain
consistent with the actual
repository implementation.

When workflow configuration
changes, relevant documentation
should also be reviewed.

Historical examples can
remain useful for explaining
implementation stages.

However, historical examples
must be distinguished from
the current configuration.

The actual repository files
remain authoritative for
the implemented behavior.

---

## 101. Production Readiness Considerations

### 101.1. Learning Implementation

The completed implementation
demonstrates the fundamental
mechanisms required for
automated container delivery.

It provides a practical
foundation for understanding
more advanced CI/CD systems.

A successful learning
implementation should not
automatically be described
as a complete production
delivery platform.

### 101.2. Repository Governance

Production environments may
require additional repository
governance mechanisms.

Examples include:

- Protected branches.
- Required status checks.
- Mandatory code review.
- Controlled merge permissions.
- Restricted workflow changes.

These controls help protect
the source code and
delivery configuration.

### 101.3. Supply Chain Security

Additional software supply
chain controls can include:

- Software Bill of Materials.
- Artifact signing.
- Build provenance.
- Artifact attestations.
- Dependency verification.
- Immutable artifact references.

These mechanisms can improve
visibility and confidence
in the origin and contents
of delivered artifacts.

They represent potential
extensions to the implemented
learning architecture.

### 101.4. Environment Separation

Production-oriented delivery
systems commonly distinguish
between multiple environments.

For example:

```text
Development
    |
    v
Testing
    |
    v
Production
```

Environment separation allows
changes to be evaluated
before reaching production.

A versioned container artifact
can be promoted between
environments without necessarily
rebuilding it for each
environment.

Environment-specific configuration
should be managed separately
from the application artifact
where appropriate.

### 101.5. Deployment Controls

A complete production delivery
architecture may require:

- Deployment approvals.
- Environment-specific permissions.
- Runtime health checks.
- Deployment verification.
- Rollback mechanisms.
- Controlled release strategies.

These mechanisms extend
the artifact delivery process
into application deployment
and runtime operations.

### 101.6. Monitoring and Observability

Production operations require
visibility into both the
delivery pipeline and
the deployed application.

Pipeline monitoring can
include:

- Execution failures.
- Execution duration.
- Publication results.
- Security validation results.

Runtime monitoring can
include:

- Application availability.
- Application logs.
- Error rates.
- Resource consumption.
- Request latency.

Pipeline monitoring and
runtime monitoring serve
different operational purposes.

### 101.7. Production Readiness Boundary

The considerations described
in this section represent
potential production extensions.

They are not a declaration
that every listed mechanism
was implemented during
this lesson.

The implemented scope remains
automated application validation,
container security validation
and controlled registry delivery.

---

## 102. Knowledge Consolidation

### 102.1. Git and Source Control

The lesson reinforced
the relationship between
source control and
automated delivery.

Relevant concepts include:

- Git repositories.
- Git branches.
- Git commits.
- Commit SHA identifiers.
- Source revision traceability.
- Isolated validation changes.

### 102.2. GitHub Actions

The lesson demonstrated
how workflow configuration
coordinates automated operations.

Relevant concepts include:

- Workflow definitions.
- Workflow events.
- Manual execution.
- Workflow jobs.
- Workflow steps.
- Execution conditions.
- Job dependencies.
- Failure propagation.
- Workflow diagnostic output.

### 102.3. Docker

The lesson connected
containerization with automated
application delivery.

Relevant concepts include:

- Container images.
- Container image construction.
- Docker build context.
- Container image tags.
- Container image distribution.
- Container artifact validation.

### 102.4. Container Security

The lesson demonstrated
the importance of evaluating
container artifacts before
publication.

Relevant concepts include:

- Known vulnerabilities.
- Security scanning.
- Scanner policies.
- Security validation results.
- Controlled artifact publication.
- Ongoing vulnerability management.

### 102.5. Azure Container Registry

The lesson demonstrated
the role of a centralized
container registry.

Relevant concepts include:

- Registry authentication.
- Registry authorization.
- Container repositories.
- Container image publication.
- Versioned image tags.
- Independent registry inspection.

### 102.6. CI/CD Architecture

The lesson established
the relationship between
individual delivery components.

Relevant concepts include:

- Continuous Integration.
- Continuous Delivery.
- Continuous Deployment.
- Application validation.
- Artifact creation.
- Artifact security validation.
- Publication eligibility.
- Artifact traceability.
- Delivery boundaries.

### 102.7. Operational Troubleshooting

The lesson reinforced
the importance of
systematic troubleshooting.

Relevant concepts include:

- Identifying the first failure.
- Reading diagnostic output.
- Understanding skipped operations.
- Separating authentication
  from authorization.
- Verifying external artifact state.
- Testing unsuccessful scenarios.
- Avoiding unnecessary configuration
  changes.

---

## 103. Lesson Completion Summary

### 103.1. Implementation Outcome

Docker Lesson 10 established
an automated container
delivery workflow using
GitHub Actions and
Azure Container Registry.

The implementation connected
application source control,
automated validation,
container construction,
security validation,
version identification and
controlled artifact publication.

### 103.2. Validation Outcome

The implemented delivery
process was evaluated
through positive and
negative execution scenarios.

The validation included
successful pipeline execution,
manual workflow execution
and intentional CI failure
on an isolated Git branch.

Registry inspection was
used to verify the
expected published application
artifact and check for
unintended new versions.

### 103.3. Documentation Outcome

The documentation records
the implementation process,
technical concepts, configuration
examples and validation approach.

It also explains the
relationship between individual
components and the complete
delivery architecture.

Direct source file snapshots
provide references to the
actual repository implementation.

Explanatory examples provide
additional context for
understanding individual
technical mechanisms.

### 103.4. Engineering Significance

The primary objective of
the lesson was not simply
to publish a container image.

The objective was to
understand how a controlled
application delivery process
can be implemented,
validated and investigated.

A reliable delivery pipeline
must do more than
execute successfully.

It must also prevent
inappropriate operations,
expose meaningful diagnostic
information and provide
traceable delivery results.

### 103.5. Final Conclusion

The completed lesson provides
a practical foundation for
integrating Docker, GitHub
Actions and Azure infrastructure
into a CI/CD architecture.

The resulting knowledge
supports subsequent work
in infrastructure automation,
container deployment and
cloud platform engineering.

The implemented delivery
pipeline demonstrates the
fundamental principles of
automated, controlled,
security-aware and traceable
application artifact delivery.

**End of Docker Lesson 10.**
