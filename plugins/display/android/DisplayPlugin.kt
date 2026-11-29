// The pace the window draws at. A phone's panel can refresh at 120 Hz while
// the app's frames take longer than that to make: asking for 60 lets each
// frame have the time of two refreshes, which reads as steady rather than
// as frames that drop at random.

package dev.mygo

import android.app.Activity
import org.json.JSONObject

/** Has the window ask for a refresh rate the frames can keep to. */
class DisplayPlugin : MyGoPlugin {
    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        when (method) {
            "pace" -> {
                val hz = args.optDouble("hz", 60.0).toFloat()
                val a = PluginHost.activity
                if (a == null) {
                    reply.failure(PluginFailure("NoActivity", "no activity shows the app"))
                    return
                }
                a.runOnUiThread { pace(a, hz) }
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("UnknownMethod", method))
        }
    }

    private fun pace(a: Activity, hz: Float) {
        val w = a.window ?: return
        @Suppress("DEPRECATION")
        val d = w.windowManager?.defaultDisplay ?: return
        // A panel that already refreshes no faster keeps the rate it has.
        if (d.refreshRate <= hz + 1f) return
        val lp = w.attributes
        lp.preferredRefreshRate = hz
        w.attributes = lp
    }
}
