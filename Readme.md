> **Archived.** This repo is no longer maintained.
> For pub/sub routing examples, see [dapr-pub-sub-deep-dive](https://github.com/diagrid-labs/dapr-pub-sub-deep-dive).

#  Dapr + JetStream Wildcard Subscription


## 1. Prerequisites

Ensure you have a Kubernetes cluster with Dapr initialized.

## 2. The Application

The Go application (`app/main.go`) demonstrates how to use Dapr to subscribe to wildcard topics in NATS JetStream.

It programmatically subscribes to `orders.>` using the `jetstream-pubsub` component.
When events are received, the `eventHandler` function:
1. Logs the **actual** topic name (e.g., `orders.created` vs the wildcard `orders.>`).
2. Parses the incoming payload (JSON/String/Bytes).
3. Routes logic based on the topic suffix (handling `orders.created` and `orders.cancelled` differently).

## 3. Install NATS 

Install NATS with jetream using Helm:

```bash
helm repo add nats https://nats-io.github.io/k8s/helm/charts/
helm install nats nats/nats --values k8s/values.yaml
```

## 4. Create the JetStream Stream

Dapr's JetStream component does not automatically create streams for wildcard topics. You must create a stream that "catches" the wildcard subject (`orders.>`) before Dapr can subscribe to it.

Run a temporary NATS box pod to create the stream:

```bash
kubectl port-forward svc/nats 4222:4222
```


```bash
nats stream add ORDERS \
  --subjects="orders.>" \
  --storage=memory \
  --defaults
```

## 5. Deploy the Dapr Component

`k8s/pubsub.yaml` configures the single durable consumer.

```yaml
apiVersion: dapr.io/v1alpha1
kind: Component
metadata:
  name: jetstream-pubsub
spec:
  type: pubsub.jetstream
  version: v1
  metadata:
  - name: natsURL
    value: "nats://nats.default.svc.cluster.local:4222"
  - name: durableName
    value: "wildcard-processor"   
  - name: queueGroupName
    value: "wildcard-group"
```


```bash
kubectl apply -f k8s/pubsub.yaml
```

## 6. Deploy the Application

Deploy the Go application:

```bash
kubectl apply -f k8s/deployment.yaml
```

## 7. Verify Subscription

Check the Dapr sidecar logs to confirm the subscription is active:

```bash
kubectl logs deploy/wildcard-processor -c daprd | grep "app is subscribed"
# Output should show: app is subscribed to the following topics: [[orders.>]]
```

## 8. Test Routing

Port-forward to the Dapr sidecar and publish different events. The application will route them based on the actual topic name.

**Terminal 1:**
```bash
kubectl port-forward deploy/wildcard-processor 3500:3500
```

**Terminal 2 (Publish Events):**
```bash
# Publish 'orders.created'
curl -X POST http://localhost:3500/v1.0/publish/jetstream-pubsub/orders.created \
  -H "Content-Type: application/json" \
  -d '{"orderId": "1001", "status": "new"}'

# Publish 'orders.cancelled'
curl -X POST http://localhost:3500/v1.0/publish/jetstream-pubsub/orders.cancelled \
  -H "Content-Type: application/json" \
  -d '{"orderId": "1002", "status": "cancelled"}'
```

## 9. Verify Output

Check the application logs to see the routing in action:

```bash
kubectl logs deploy/wildcard-processor -c processor
```

**Expected Output:**
```text
[Processor] Received Event:
  - Actual Topic: orders.created
  => ACTION: Creating order...

[Processor] Received Event:
  - Actual Topic: orders.cancelled
  => ACTION: Cancelling order...
```
