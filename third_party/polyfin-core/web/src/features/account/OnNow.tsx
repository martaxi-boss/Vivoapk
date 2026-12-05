import { useMutation, useQuery } from '@tanstack/react-query'
import { fetchOwnOnNow, queryClient, queryKeys, saveOwnOnNow, type OwnOnNow } from '@/api'
import { errorMessage } from '@/format'
import { useI18n } from '@/i18n'
import { InlineError, SettingRow, SkeletonRows, useToast } from '@/ui'

/** The user's choice for On Now, which the page also reads to show its section. */
export function useOwnOnNow() {
  return useQuery({ queryKey: queryKeys.ownOnNow, queryFn: ({ signal }) => fetchOwnOnNow(signal) })
}

/**
 * My account › Live TV: Favorite channels only, saved as it changes. On Now lists the user's
 * favorite channels first; with it, those alone, or every channel when they air nothing.
 */
export function OwnOnNow() {
  const { t } = useI18n()
  const text = t.account.onNow
  const toast = useToast()
  const current = useOwnOnNow()
  const save = useMutation({
    mutationFn: saveOwnOnNow,
    onSuccess: (saved) => {
      queryClient.setQueryData<OwnOnNow>(queryKeys.ownOnNow, saved)
      toast(saved.favoritesOnly ? text.on : text.off)
    },
  })

  if (current.isPending) return <SkeletonRows rows={1} boxed label={t.common.loading} />
  if (current.isError) {
    return (
      <InlineError onRetry={() => void current.refetch()} retrying={current.isFetching}>
        {errorMessage(t, current.error)}
      </InlineError>
    )
  }
  return (
    <SettingRow
      kind="switch"
      label={text.favoritesOnly}
      help={text.favoritesOnlyHelp}
      checked={current.data.favoritesOnly}
      onChange={(on) => save.mutate(on)}
      disabled={save.isPending}
      error={save.isError ? errorMessage(t, save.error) : undefined}
    />
  )
}
