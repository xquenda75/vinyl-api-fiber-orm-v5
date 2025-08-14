
# Docker image name
DOCKER_IMAGE=vinylapi

# ******** Compila el proyecto *********
docker-build:
	docker build -t $(DOCKER_IMAGE) .	
docker-run:
	docker run -p 3001:3001 $(DOCKER_IMAGE)
go-build:
	go build -o cmd/vinylapi ./cmd/
# *************************************
#Inicia sesion en AWS ECR
aws-ecr-login:
	aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin 511975902772.dkr.ecr.us-east-1.amazonaws.com/vinylapi
# Vincula el tag latest con el tag de la imagen en AWS
docker-tag:
	docker tag $(DOCKER_IMAGE):latest 511975902772.dkr.ecr.us-east-1.amazonaws.com/vinylapi:latest
docker-images:
	docker images
# Sube la imagen al repositorio de AWS ECR
docker-push:
	docker push 511975902772.dkr.ecr.us-east-1.amazonaws.com/vinylapi:latest
# Actualiza el kubeconfig para que kubectl pueda acceder al cluster de AWS EKS
aws-eks-update-kubeconfig:
	aws eks --region us-east-1 update-kubeconfig --name vinylapi-eks

kubectl-get-all:
	kubectl get all
# Crea el deployment en el cluster de AWS EKS
kubectl-create-deployment:
	kubectl create -f deploy.yml
# Muestra los pods que se estan ejecutando en el cluster
kubectl-get-pods:
	kubectl get pods
# Elimina un pod en particular
kubectl-delete-pod:
	kubectl delete pod/vinylapp-kube-deploy-76f897d968-28pzw
# Elimina el deployment
kubectl-delete-deployment:
	kubectl delete -f deploy.yml
# Muestra en tiempo real el estatus de los pods que se estan ejecutando en el cluster
kubectl-get-pods-watch:
	kubectl get pods --watch

kubectl-create-service-node-port:
	kubectl create -f serviceNodePort.yml

# Escala el deployment a 1 replica
kubectl-scale:
	kubectl scale --replicas=1 -f deploy.yml --replicas=1 -f deploy.yml

docker-delete-image:
	docker rmi $(DOCKER_IMAGE):latest
	docker rmi 511975902772.dkr.ecr.us-east-1.amazonaws.com/vinylapi:latest
# ********** Elimina el cluster de AWS EKS **********


# 1) Crear en AWS ECR el repositorio
# 2) Crear en AWS EKS 
# 3) Crear en AWS IAM el rol para el servicio de EKS
# 4) Crear en AWS IAM el rol para el servicio de EC2 que se usará para el nodo
# 5) Crear en AWS EKS los workers nodes que son basicamente instancias EC2
# 6) Deployment en AWS EKS
# 7) Crear el servicio de node port para poder acceder al servicio desde el exterior

#Pasos para eliminar
#Desde la consola de AWS eliminar el cluster de EKS
#1) Eliminar el NodeGroup => NodeGroup1-WorkerNodes => se eliminan las ec2 vinculadas
#2) Eliminar el EKS => Cluster
#3) Eliminar el repositorio de ECR
#4) Eliminar el rol de IAM para el servicio de EKS *opcional
#5) Eliminar el rol de IAM para el servicio de EC2 *opcional
#6) Eliminar el servicio de node port


