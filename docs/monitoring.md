# Monitoring

Two layers: email alarms from CloudWatch when the DB is in trouble, and `deploy traffic` on the host to see why.

## On the host

```sh
deploy traffic        # last hour
deploy traffic 24h    # any docker --since value
```

Shows status codes (403 blocked bot, 429 rate limited, 503 DB busy), page cache hit rate, top user agents and IPs, the slowest requests, and how many requests the server shed because the DB was busy.

## CloudWatch alarms (one-time setup)

Run once from a machine with AWS credentials for the account that owns `v3-mainnet-relayer-db` (us-east-1). Costs about $0.30/month.

```sh
export AWS_REGION=us-east-1 DB=v3-mainnet-relayer-db EMAIL=you@example.com

TOPIC=$(aws sns create-topic --name sodaxscan-alerts --query TopicArn --output text)
aws sns subscribe --topic-arn "$TOPIC" --protocol email --notification-endpoint "$EMAIL"
# confirm the subscription link in your inbox

alarm() {
  aws cloudwatch put-metric-alarm --alarm-name "$DB-$1" --namespace AWS/RDS --metric-name "$2" \
    --dimensions Name=DBInstanceIdentifier,Value=$DB --statistic Average --period 300 \
    --evaluation-periods "$3" --threshold "$4" --comparison-operator "$5" \
    --alarm-actions "$TOPIC" --ok-actions "$TOPIC" --treat-missing-data notBreaching
}

alarm cpu-high        CPUUtilization   3 70  GreaterThanThreshold
alarm cpu-credits-low CPUCreditBalance 1 50  LessThanThreshold
alarm memory-low      FreeableMemory   3 200000000 LessThanThreshold
```

| Alarm | Fires when | Usually means |
|---|---|---|
| `cpu-high` | CPU above 70% for 15 min | Bot traffic or a bad query. Run `deploy traffic`. |
| `cpu-credits-low` | Fewer than 50 CPU credits left | The instance is about to be throttled to baseline. Act now. |
| `memory-low` | Under 200 MB free for 15 min | Too many connections or a heavy query. |

When an alarm fires, check in this order: `deploy traffic`, RDS Performance Insights "Top SQL" for the same window, then `pg_stat_activity` (read only).
