# Kubernetes Deployment for Dinner Roulette

This directory contains Kubernetes manifests to deploy the Dinner Roulette application.

## Architecture

- **Namespace**: `dinner-roulette` - All resources are deployed in this namespace
- **MySQL**: StatefulSet with 1 replica (persistent storage)
- **Backend**: Deployment with 2 replicas
- **Frontend**: Deployment with 1 replica

**Note**: For MySQL, a StatefulSet with 1 replica is used for data persistence. True MySQL replication (2+ replicas) requires a MySQL Operator or custom setup. The current setup uses a single MySQL instance with persistent storage.

## Prerequisites

1. Kubernetes cluster (1.19+)
2. kubectl configured to access your cluster
3. Docker images built and pushed to a container registry
4. Storage class configured in your cluster (for MySQL persistent volume)

## Quick Start

### 1. Build and Push Docker Images

First, build and push your Docker images to a container registry:

```bash
# Build images
docker build -t your-registry/dinner-roulette-backend:latest ./server
docker build -t your-registry/dinner-roulette-frontend:latest ./web

# Push to registry
docker push your-registry/dinner-roulette-backend:latest
docker push your-registry/dinner-roulette-frontend:latest
```

### 2. Update Image References

Edit the deployment files to use your image registry:

- `backend-deployment.yaml`: Update `image: dinner-roulette-backend:latest`
- `frontend-deployment.yaml`: Update `image: dinner-roulette-frontend:latest`

### 3. Configure Secrets

Edit `secret.yaml` and update:
- `MYSQL_ROOT_PASSWORD`: Strong password for MySQL root
- `MYSQL_PASSWORD`: Strong password for MySQL user
- `DATABASE_URL`: Should match the MySQL service name

### 4. Deploy

Deploy all resources in order:

```bash
# Create namespace
kubectl apply -f namespace.yaml

# Create ConfigMap and Secret
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml

# Create MySQL persistent volume claim
kubectl apply -f mysql-pvc.yaml

# Deploy MySQL
kubectl apply -f mysql-statefulset.yaml

# Wait for MySQL to be ready
kubectl wait --for=condition=ready pod -l app=mysql -n dinner-roulette --timeout=300s

# Deploy Backend
kubectl apply -f backend-deployment.yaml

# Deploy Frontend
kubectl apply -f frontend-deployment.yaml

# (Optional) Deploy Ingress
kubectl apply -f ingress.yaml
```

Or deploy everything at once:

```bash
kubectl apply -f .
```

## Verify Deployment

```bash
# Check all pods are running
kubectl get pods -n dinner-roulette

# Check services
kubectl get svc -n dinner-roulette

# Check MySQL pod logs
kubectl logs -l app=mysql -n dinner-roulette

# Check backend pod logs
kubectl logs -l app=backend -n dinner-roulette

# Check frontend pod logs
kubectl logs -l app=frontend -n dinner-roulette
```

## Access the Application

### Using Service (NodePort/LoadBalancer)

```bash
# Get the frontend service external IP/port
kubectl get svc frontend-service -n dinner-roulette

# Access via the external IP or use port-forward
kubectl port-forward -n dinner-roulette svc/frontend-service 3000:80
```

Then access: http://localhost:3000

### Using Ingress

If using Ingress, add the hostname to your `/etc/hosts` or DNS:
```
<ingress-ip> dinner-roulette.local
```

Then access: http://dinner-roulette.local

## Scaling

```bash
# Scale backend to more replicas
kubectl scale deployment backend -n dinner-roulette --replicas=3

# Scale frontend
kubectl scale deployment frontend -n dinner-roulette --replicas=2
```

**Note**: MySQL StatefulSet scaling requires special handling for replication.

## Updating Configuration

### Update Secrets

```bash
# Edit secret (base64 encoded)
kubectl edit secret dinner-roulette-secrets -n dinner-roulette

# Or delete and recreate
kubectl delete secret dinner-roulette-secrets -n dinner-roulette
kubectl apply -f secret.yaml

# Restart pods to pick up new secrets
kubectl rollout restart deployment backend -n dinner-roulette
kubectl rollout restart deployment frontend -n dinner-roulette
```

### Update ConfigMap

```bash
kubectl edit configmap dinner-roulette-config -n dinner-roulette
kubectl rollout restart deployment backend -n dinner-roulette
kubectl rollout restart deployment frontend -n dinner-roulette
```

## Database Initialization

The MySQL container will auto-create the database, but you may need to initialize the schema. You can do this by:

1. Running the fix-database script inside a pod
2. Or connecting to MySQL and running the schema creation

```bash
# Connect to MySQL pod
kubectl exec -it mysql-0 -n dinner-roulette -- mysql -u root -prootpassword recipe_server

# Or run initialization script
kubectl exec -it mysql-0 -n dinner-roulette -- mysql -u recipe_user -precipe_password recipe_server < schema.sql
```

## Troubleshooting

### Pods not starting

```bash
# Describe pod to see events
kubectl describe pod <pod-name> -n dinner-roulette

# Check pod logs
kubectl logs <pod-name> -n dinner-roulette

# Check previous logs if pod crashed
kubectl logs <pod-name> -n dinner-roulette --previous
```

### MySQL connection issues

```bash
# Check MySQL is ready
kubectl get pods -l app=mysql -n dinner-roulette

# Test connection from backend pod
kubectl exec -it <backend-pod> -n dinner-roulette -- wget -O- http://mysql-service:3306
```

### Image pull errors

Ensure:
1. Images are pushed to registry
2. Image names in deployments match registry paths
3. Cluster has access to registry (image pull secrets if needed)

## Cleanup

To remove all resources:

```bash
kubectl delete namespace dinner-roulette
```

Or delete individual resources:

```bash
kubectl delete -f .
```

## Notes

- **MySQL Replication**: For true MySQL replication with 2+ replicas, consider using:
  - MySQL Operator for Kubernetes
  - Percona XtraDB Cluster
  - Custom StatefulSet with replication configuration
  
- **Storage**: Update `storageClassName` in `mysql-pvc.yaml` to match your cluster's storage class

- **Ingress**: Requires an ingress controller (e.g., nginx-ingress) installed in your cluster

- **Image Registry**: Update image references to use your container registry

