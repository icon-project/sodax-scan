import { Suspense } from 'react'
import { notFound } from 'next/navigation'
import Link from 'next/link'
import Spinner from '@/components/spinner'
import FetchData from '@/lib/fetch-data'
import helper from '@/lib/helper'
import MessageDetail from '@/components/message-detail'
import IntentSiblings from '@/components/intent-siblings'
import PageTitle from '@/components/page-title'
import { Hero, HeroOverlap } from '@/components/hero'
import { isAdmin } from '@/lib/admin-server'
import { TycoonReplayLink } from '@/components/tycoon-link'
import { tycoonMessageId } from '@/lib/tycoon'

export default async function MessageDetailPage({ params, searchParams }) {
    const { id } = params
    const rs = await FetchData.getMessageById(id)

    const msgData = rs.data[0]
    if (!msgData) {
        notFound()
    }

    let intentTxHash = msgData.intent_tx_hash
    try {
        intentTxHash = await helper.resolveIntentTxHash(msgData, FetchData.search)
    } catch (err) {
        console.error(`Intent hash lookup failed for message ${id}, mint tx ${msgData.mint_tx_hash}:`, err)
    }

    // If this message belongs to an intent, fetch siblings server-side for the
    // initial render. The client component takes over polling for new siblings
    // while the parent message is still young.
    let initialSiblings = []
    let siblingsMeta = rs.meta
    if (intentTxHash) {
        try {
            const related = await FetchData.search(intentTxHash)
            initialSiblings = (related.data || []).filter((m) => m.id !== msgData.id)
            siblingsMeta = related.meta || rs.meta
        } catch {
            // Non-fatal: empty initial list, client will retry if young.
        }
    }

    return (
        <div>
            <Hero>
                <div className="flex flex-col items-start gap-1 sm:flex-row sm:items-end sm:justify-between sm:gap-4">
                    <div className="min-w-0 w-full sm:w-auto">
                        <PageTitle before="Message" accent="info" />
                    </div>
                    <div className="pb-2 sm:pb-6 shrink-0">
                        <TycoonReplayLink id={tycoonMessageId(msgData.id) ?? tycoonMessageId(id)} />
                    </div>
                </div>
            </Hero>

            <HeroOverlap>
                <Suspense fallback={<Spinner />}>
                    <MessageDetail msgData={{ ...msgData, intent_tx_hash: intentTxHash }} meta={rs.meta} isAdmin={isAdmin()}></MessageDetail>
                </Suspense>
            </HeroOverlap>

            {intentTxHash && (
                <IntentSiblings
                    initialSiblings={initialSiblings}
                    meta={siblingsMeta}
                    intentTxHash={intentTxHash}
                    currentMessageId={msgData.id}
                    parentCreatedAtSec={Number(msgData.created_at) || 0}
                />
            )}

            <div className="py-4 flex flex-row-reverse">
                <Link className="hover:underline underline-offset-2 text-sm pr-2" href={`/`}>
                    Back to Messages
                </Link>
            </div>
        </div>
    )
}
